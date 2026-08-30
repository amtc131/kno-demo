/// <reference types="vite/client" />

interface ImportMetaEnv {
  /**
   * URL base de la API de KNO. Vacía o sin definir = el frontend resuelve los
   * negocios con su configuración local (ver `apiClient.isApiConfigured`).
   */
  readonly VITE_API_URL?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
