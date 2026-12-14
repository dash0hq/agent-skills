# Linux system package fixtures

These fixtures back the Linux system package scenarios in `evals/custom/scenarios/linux_packages.go`.
Each scenario treats the final stage of a fixture's Dockerfile as the Linux host the service runs on, and the agent instruments the service by installing the upstream OpenTelemetry or the Dash0 system packages into it, without changing the application.
Every runtime runs on a DEB host and on an RPM host.

## DEB hosts

The Java, Python, and Ruby DEB scenarios reuse `java-service`, `python-service`, and `ruby-service`, whose base images are already Debian or Ubuntu.
The 2 fixtures below exist because the plain service fixtures cannot host the packages:

| Fixture | Application | Why it differs from the service fixture |
| --- | --- | --- |
| `nodejs-host` | `nodejs-service`, unchanged | `node:22-bookworm-slim` instead of `node:22-alpine`: the packages exist only for glibc distributions |
| `dotnet-host` | `dotnet-service`, retargeted to `net10.0` | The upstream .NET package instruments only .NET 10 and newer |

## RPM hosts

The `<runtime>-ubi` fixtures run the same applications on Red Hat Universal Base Image 9, which stands in for a Red Hat Enterprise Linux 9 host.
The final stage installs the runtime from the UBI repositories, as a host would from its own: `java-21-openjdk-headless`, the `nodejs:22` module stream, `python3.12`, `aspnetcore-runtime-10.0`, and the `ruby:3.3` module stream.
Java and .NET still build in the upstream build images; only the final stage is UBI.

| Fixture | Application | Runtime on the host |
| --- | --- | --- |
| `java-ubi` | `java-service`, unchanged | OpenJDK 21 |
| `nodejs-ubi` | `nodejs-service`, unchanged | Node.js 22 |
| `python-ubi` | `python-service`, unchanged | Python 3.12, because the RHEL 9 default Python 3.9 is too old for the packages |
| `dotnet-ubi` | `dotnet-host`, unchanged | ASP.NET Core 10 |
| `ruby-ubi` | `ruby-service`, unchanged | Ruby 3.3, because the RHEL 9 default Ruby 3.0 is too old for the Dash0 package |

`TestLinuxPackagesUBIFixturesMatchTheirApplications` fails when the application files of a UBI fixture drift from the fixture it copies.
