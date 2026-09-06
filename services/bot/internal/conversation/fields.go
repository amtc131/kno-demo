package conversation

import "context"

/*
 * onFields atiende los pasos de servicio, día y hora.
 *
 * No decide nada por sí mismo: le pide a fill que resuelva lo que pueda del
 * mensaje y traduce el hueco que quede en la pregunta correspondiente. Si no
 * queda ninguno, la conversación pasa al nombre o directamente a la
 * confirmación, que sigue siendo la única puerta hacia CreateAppointment.
 */
func (s *Service) onFields(ctx context.Context, in Input, state State, text string, trace *AITrace) (string, bool, error) {
	filled, res, err := s.fill(ctx, in, state, text)
	if err != nil {
		return s.giveUpOnError(ctx, in, err)
	}

	/*
	 * fill no pudo usar nada del mensaje. Antes de repetir la pregunta se mira
	 * si lo que traía era una corrección de algo ya elegido: en mitad de la
	 * lista de horas, "mejor el martes" habla del día, no de la hora, y
	 * responder "no entendí la hora" sería no haber escuchado.
	 *
	 * Solo entra si toca un campo ya resuelto. Si hablara del que falta, fill
	 * ya lo habría intentado con el mismo resolver y volver a pasarlo no
	 * añadiría nada.
	 */
	if res.Filled == 0 && len(res.Candidates) == 0 && res.Need != "" {
		intent := detectRepair(text, bookableServices(in.Services), s.localNow(in))
		if intent.changes(state) {
			return s.onRepair(ctx, in, state, intent)
		}
	}

	/*
	 * Nadie entendió nada: última parada, el intérprete.
	 *
	 * Va aquí y en ningún otro sitio, que es lo que garantiza una sola llamada
	 * por turno: la corrección ya tuvo su oportunidad, y el sí/no y el nombre se
	 * resuelven en otros pasos que no pasan por aquí. Lo que devuelva se
	 * revalida contra el catálogo, los días abiertos y los huecos reales; si no
	 * valida, el turno termina en el retry de siempre. Ver hint.go.
	 */
	if s.hinter != nil && hintable(text, res) {
		if hinted, hintedRes, ok := s.fromHints(ctx, in, state, text, filled, trace); ok {
			// El turno avanzó, aunque haya sido con ayuda: no es un intento
			// fallido del cliente.
			hinted.Attempts = 0
			return s.render(ctx, in, hinted, hintedRes)
		}
	}

	state = filled

	/*
	 * Un mensaje que no aportó nada cuenta como intento fallido; uno que avanzó
	 * algo reinicia la cuenta, aunque todavía falten campos: preguntar por lo
	 * que falta es progreso, no un fallo del cliente.
	 */
	if res.Filled > 0 {
		state.Attempts = 0
	}

	return s.render(ctx, in, state, res)
}

/*
 * render traduce el hueco que dejó fill en la pregunta que toca, o cierra los
 * tres campos y pasa a confirmar.
 *
 * Lo comparten Start y onFields: el primer mensaje y los siguientes se
 * responden con la misma lógica.
 */
func (s *Service) render(ctx context.Context, in Input, state State, res fillResult) (string, bool, error) {
	switch res.Need {
	case StepService:
		return s.askServiceStep(ctx, in, state, res)
	case StepDay:
		return s.askDayStep(ctx, in, state, res)
	case StepSlot:
		return s.askSlotStep(ctx, in, state, res)
	}

	// Servicio, día y hora resueltos.
	note := ""
	if res.Repaired {
		note = "Perfecto, lo cambio."
	}
	if res.Approx {
		if note != "" {
			note += " "
		}
		note += "Lo más cercano que tengo es a las " + clock(state.SlotStart) + "."
	}

	if state.CustomerName != "" {
		return s.askConfirm(ctx, in, state, note)
	}

	state.Step = StepName
	if err := s.store.Save(ctx, in.Business.ID, in.Phone, state); err != nil {
		return "", false, err
	}

	/*
	 * Todavía no hay confirmación donde enseñar lo elegido, y una corrección
	 * que no se ve es una corrección que el cliente no puede revisar: se dice
	 * aquí con qué quedó.
	 */
	if res.Repaired {
		note = "Perfecto, lo cambio: " + serviceName(in.Services, state.ServiceID) +
			", " + longDate(state.SlotStart) + " a las " + clock(state.SlotStart) + "."
		if res.Approx {
			note += " Es lo más cercano que tengo."
		}
	}

	if note != "" {
		note += " "
	}
	return note + "¿A nombre de quién la agendo?", true, nil
}

/*
 * askServiceStep pide el servicio.
 *
 * Con candidatos se enseñan solo esos, ya reducidos en el estado por fill: el
 * número que responda el cliente señala a lo que acaba de ver.
 */
func (s *Service) askServiceStep(ctx context.Context, in Input, state State, res fillResult) (string, bool, error) {
	state.Step = StepService
	offered := s.serviceOptions(in, state)
	state.ServiceIDs = serviceIDs(offered)

	if len(res.Candidates) > 1 {
		return s.retry(ctx, in, state,
			"¿Cuál de estos?\n\n"+numbered(serviceLabels(offered))+
				"\n\nResponde con el número o el nombre.")
	}

	return s.retry(ctx, in, state,
		"No entendí cuál. Dime el número o el nombre del servicio.")
}

/*
 * askDayStep pide la fecha.
 *
 * Cuando el mensaje ya aportó algo —el servicio, por ejemplo— se enseña la
 * lista de días. Cuando no aportó nada, es que el cliente respondió algo que no
 * se entendió, y se le dice justo eso en vez de repetirle la lista entera.
 */
func (s *Service) askDayStep(ctx context.Context, in Input, state State, res fillResult) (string, bool, error) {
	if len(res.Candidates) > 1 {
		labels := make([]string, 0, len(state.Days))
		for _, d := range state.Days {
			labels = append(labels, longDate(d))
		}
		state.Step = StepDay
		return s.retry(ctx, in, state,
			"¿Cuál de estos días?\n\n"+numbered(labels)+"\n\nResponde con el número.")
	}

	/*
	 * El día se entendió, pero ese día no se abre. Se dice con sus palabras y
	 * se enseñan los días que sí, que es información que ya se tiene: repetir
	 * "no entendí" sería mentir y dejar al cliente probando a ciegas.
	 */
	if res.ClosedDay != "" {
		reply, ok := s.askDay(ctx, in, state, "No abrimos "+res.ClosedDay+". Estos días sí:")
		if !ok {
			return s.giveUp(ctx, in)
		}
		return reply, true, nil
	}

	if res.Filled == 0 && !res.DayExhausted && res.Asked == StepDay {
		state.Step = StepDay
		return s.retry(ctx, in, state,
			"No entendí qué día. Dime el número, el día de la semana o *mañana*.")
	}

	header := ""
	if res.DayExhausted {
		header = "Ese día ya no tiene horarios libres. Estos días sí:"
	}

	reply, ok := s.askDay(ctx, in, state, header)
	if !ok {
		return s.giveUp(ctx, in)
	}
	return reply, true, nil
}

// askSlotStep pide la hora, con la misma distinción entre "avanzamos y ahora
// toca elegir" y "respondiste algo que no entendí".
func (s *Service) askSlotStep(ctx context.Context, in Input, state State, res fillResult) (string, bool, error) {
	if res.Filled == 0 && res.Asked == StepSlot {
		state.Step = StepSlot
		return s.retry(ctx, in, state,
			"No entendí la hora. Dime el número o la hora, por ejemplo 10:15.")
	}

	reply, ok, err := s.askSlot(ctx, in, state, "")
	if err != nil {
		return s.giveUpOnError(ctx, in, err)
	}
	if !ok {
		// El día se quedó sin huecos entre que se ofreció y ahora.
		reply, ok := s.askDay(ctx, in, state, "Ese día ya no tiene horarios libres. Estos días sí:")
		if !ok {
			return s.giveUp(ctx, in)
		}
		return reply, true, nil
	}
	return reply, true, nil
}
