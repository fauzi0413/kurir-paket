# =========================================================================
# Production Dockerfile untuk Frontend (Three.js Web Game)
# Menggunakan Nginx Alpine ringan (<25 MB) dengan Gzip & Reverse Proxy
# =========================================================================

FROM nginx:alpine

# Hapus default website Nginx
RUN rm -rf /usr/share/nginx/html/*

# Salin konfigurasi Nginx kustom
COPY nginx.conf /etc/nginx/conf.d/default.conf

# Salin file frontend statis ke webroot
COPY . /usr/share/nginx/html

# Buat script runtime untuk menginjeksi variabel .env ke js/env.js saat container start
RUN printf '#!/bin/sh\nmkdir -p /usr/share/nginx/html/js\ncat <<EOF > /usr/share/nginx/html/js/env.js\nwindow.__ENV__ = {\n  GOOGLE_CLIENT_ID: "${GOOGLE_CLIENT_ID:-}",\n  API_BASE_URL: "${API_BASE_URL:-}"\n};\nEOF\n' > /docker-entrypoint.d/40-generate-env.sh \
    && chmod +x /docker-entrypoint.d/40-generate-env.sh

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
