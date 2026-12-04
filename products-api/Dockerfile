FROM node:20-bookworm-slim

WORKDIR /app

ENV NODE_ENV=production \
    PORT=8003 \
    DB_PATH=/data/products.db

RUN mkdir -p /data

COPY package.json ./
RUN npm install --omit=dev

COPY init.sql index.js ./

EXPOSE 8003

CMD ["npm", "start"]
