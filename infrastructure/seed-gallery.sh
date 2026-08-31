#!/usr/bin/env bash
# Siembra la galería de un negocio con imágenes reales, para desarrollo.
#
#   ./infrastructure/seed-gallery.sh yin-barber foto1.jpg foto2.jpg
#
# Sube cada archivo al servicio de imágenes y publica el gallery_item
# correspondiente. El título es neutral a propósito: no se inventa el trabajo
# del negocio.
set -euo pipefail

BUSINESS_ID="${1:?uso: seed-gallery.sh <businessId> <imagen>...}"
shift
IMAGE_URL="${IMAGE_URL:-http://localhost:8083}"

position=1
for file in "$@"; do
    image_id=$(curl -sf -F "businessId=${BUSINESS_ID}" -F "image=@${file}" \
        "${IMAGE_URL}/api/v1/images" |
        sed -n 's/.*"id":"\([^"]*\)".*/\1/p')

    if [ -z "$image_id" ]; then
        echo "no se pudo subir ${file}" >&2
        exit 1
    fi

    docker compose exec -T postgres psql -U kno -d kno -v ON_ERROR_STOP=1 -c "
        INSERT INTO gallery_items
            (business_id, gallery_item_id, image_id, title, alt_text, position, published)
        VALUES
            ('${BUSINESS_ID}', 'gal-${image_id}', '${image_id}',
             'Trabajo reciente', 'Trabajo reciente de ${BUSINESS_ID}', ${position}, TRUE)
        ON CONFLICT DO NOTHING;" >/dev/null

    echo "${file} -> imagen ${image_id}, posición ${position}"
    position=$((position + 1))
done
