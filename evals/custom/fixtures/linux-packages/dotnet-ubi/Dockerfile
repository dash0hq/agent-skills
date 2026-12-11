# Eval fixture: the dotnet-service application, retargeted to .NET 10, on a
# Red Hat Enterprise Linux 9 host, built from Red Hat Universal Base Image 9 (see
# evals/custom/fixtures/linux-packages/README.md). The final stage stands in
# for the Linux host the service runs on as a plain process; the runtime comes
# from the host's own RPM repositories.
#
#   docker build -t dotnet-ubi-eval .
FROM mcr.microsoft.com/dotnet/sdk:10.0 AS build
WORKDIR /src
COPY *.csproj ./
RUN dotnet restore
COPY . .
RUN dotnet publish -c Release -o /out --no-restore

FROM registry.access.redhat.com/ubi9/ubi:9.9
RUN dnf install -y aspnetcore-runtime-10.0 && dnf clean all
WORKDIR /app
COPY --from=build /out .
EXPOSE 8080
ENTRYPOINT ["dotnet", "dotnet-service.dll"]
