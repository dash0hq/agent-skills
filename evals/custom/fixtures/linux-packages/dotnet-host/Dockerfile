# Eval fixture: the dotnet-service application, retargeted to .NET 10, on an
# Ubuntu 24.04 host (see evals/custom/fixtures/linux-packages/README.md). The
# final stage stands in for the Linux host the service runs on as a plain
# process; .NET 10 because the upstream .NET package instruments only .NET 10
# and newer.
#
#   docker build -t dotnet-host-eval .
FROM mcr.microsoft.com/dotnet/sdk:10.0 AS build
WORKDIR /src
COPY *.csproj ./
RUN dotnet restore
COPY . .
RUN dotnet publish -c Release -o /out --no-restore

FROM mcr.microsoft.com/dotnet/aspnet:10.0
WORKDIR /app
COPY --from=build /out .
EXPOSE 8080
ENTRYPOINT ["dotnet", "dotnet-service.dll"]
