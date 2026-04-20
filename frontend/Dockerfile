FROM node:18-alpine
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
# Vite needs to be told to listen on all network interfaces
CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]