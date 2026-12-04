# Web admin (Next.js) untuk VPS (dokumen 50 §7). Konteks build: akar repo (butuh folder design/ untuk check:design).
FROM node:24-alpine AS build
WORKDIR /repo
COPY design ./design
COPY admin/package.json admin/package-lock.json ./admin/
RUN cd admin && npm ci
COPY admin ./admin
RUN cd admin && npm run build && npm prune --omit=dev

FROM node:24-alpine
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1
WORKDIR /app
COPY --from=build --chown=node:node /repo/admin ./
USER node
EXPOSE 3000
CMD ["npm", "start"]
