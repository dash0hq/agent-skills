# Eval fixture: the ruby-service application on a Red Hat Enterprise Linux 9 host,
# built from Red Hat Universal Base Image 9 (see
# evals/custom/fixtures/linux-packages/README.md). The final stage stands in
# for the Linux host the service runs on as a plain process; the runtime comes
# from the host's own RPM repositories.
#
#   docker build -t ruby-ubi-eval .
FROM registry.access.redhat.com/ubi9/ubi:9.9
RUN dnf module enable -y ruby:3.3 && dnf install -y ruby rubygem-bundler && dnf clean all
WORKDIR /app
COPY Gemfile ./
RUN bundle install
COPY . .
EXPOSE 8080
CMD ["sh", "-c", "bundle exec rackup --server webrick --host 0.0.0.0 --port ${PORT:-8080}"]
