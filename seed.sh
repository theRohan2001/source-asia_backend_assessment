#!/usr/bin/env bash
# seed.sh — creates 1 000 products with 10 image URLs each.
# Usage: bash seed.sh [base_url]
# Example: bash seed.sh http://localhost:8080
#
# Requires: curl, jq (optional — jq used only for pretty-print of last response)

BASE=${1:-http://localhost:8080}
TOTAL=1000
IMAGES_PER_PRODUCT=10

echo "Seeding $TOTAL products against $BASE ..."

for i in $(seq 1 $TOTAL); do
  SKU=$(printf "SKU-%04d" "$i")

  # Build image_urls JSON array
  IMAGES="["
  for j in $(seq 1 $IMAGES_PER_PRODUCT); do
    IMAGES="${IMAGES}\"https://cdn.example.com/products/${SKU}/img-${j}.jpg\""
    [ $j -lt $IMAGES_PER_PRODUCT ] && IMAGES="${IMAGES},"
  done
  IMAGES="${IMAGES}]"

  BODY=$(cat <<EOF
{
  "name": "Product $i",
  "sku": "$SKU",
  "image_urls": $IMAGES,
  "video_urls": ["https://cdn.example.com/products/${SKU}/demo.mp4"]
}
EOF
)

  STATUS=$(curl -s -o /dev/null -w "%{http_code}" \
    -X POST "$BASE/products" \
    -H "Content-Type: application/json" \
    -d "$BODY")

  if [ "$STATUS" != "201" ]; then
    echo "  [WARN] Product $i returned HTTP $STATUS"
  fi

  # Progress every 100
  if [ $((i % 100)) -eq 0 ]; then
    echo "  ... $i / $TOTAL created"
  fi
done

echo ""
echo "Done. Testing GET /products?limit=20 performance:"
time curl -s "$BASE/products?limit=20" | (command -v jq &>/dev/null && jq '.total, (.data | length)' || cat)