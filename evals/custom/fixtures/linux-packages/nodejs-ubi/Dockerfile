# Eval fixture: the nodejs-service application on a Red Hat Enterprise Linux 9 host,
# built from Red Hat Universal Base Image 9 (see
# evals/custom/fixtures/linux-packages/README.md). The final stage stands in
# for the Linux host the service runs on as a plain process; the runtime comes
# from the host's own RPM repositories.
#
#   docker build -t nodejs-ubi-eval .
FROM registry.access.redhat.com/ubi9/ubi:9.9
RUN dnf module enable -y nodejs:22 && dnf install -y nodejs npm && dnf clean all
ENV NODE_ENV=production
WORKDIR /app
COPY package*.json ./
RUN npm install --omit=dev
COPY . .
EXPOSE 8080
CMD ["node", "server.js"]
