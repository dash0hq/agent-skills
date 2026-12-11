# Eval fixture: the python-service application on a Red Hat Enterprise Linux 9 host,
# built from Red Hat Universal Base Image 9 (see
# evals/custom/fixtures/linux-packages/README.md). The final stage stands in
# for the Linux host the service runs on as a plain process; the runtime comes
# from the host's own RPM repositories.
#
#   docker build -t python-ubi-eval .
FROM registry.access.redhat.com/ubi9/ubi:9.9
RUN dnf install -y python3.12 python3.12-pip && dnf clean all
WORKDIR /app
COPY requirements.txt ./
RUN python3.12 -m pip install --no-cache-dir -r requirements.txt
COPY . .
EXPOSE 8080
CMD ["python3.12", "app.py"]
