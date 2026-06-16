# IIS reverse proxy (speedtest.tcenter.kg)

## Topology

```text
Client
  -> IIS 192.168.120.3 :443 (SSL)
  -> http://192.168.120.2:8095 (Docker host, speedtest container)
```

Inside the container there is **no nginx** — Go Fiber serves API + SPA on `SERVER_PORT` (8095).

## Files

| File | Purpose |
|------|---------|
| `speedtest.tcenter.kg.web.config` | Site `web.config` |
| `applicationHost.speedtest.tcenter.kg.snippet.xml` | Server-level ARR / allowed variables / site stub |

## Setup on Windows (192.168.120.3)

### 1. Install modules

- [URL Rewrite 2.x](https://www.iis.net/downloads/microsoft/url-rewrite)
- [Application Request Routing 3.x](https://www.iis.net/downloads/microsoft/application-request-routing)

### 2. Enable ARR proxy (server level)

IIS Manager -> click **server name** (not site) ->
**Application Request Routing Cache** -> **Server Proxy Settings** -> check **Enable proxy** -> Apply.

Or PowerShell (admin):

```powershell
Import-Module WebAdministration
Set-WebConfigurationProperty -pspath 'MACHINE/WEBROOT/APPHOST' `
  -filter "system.webServer/proxy" -name "enabled" -value "True"
```

### 3. Allow rewrite server variables (required)

Without this step IIS returns **500** when `web.config` sets `serverVariables`.

Edit `%windir%\System32\inetsrv\config\applicationHost.config`.
Inside `<system.webServer>` add:

```xml
<rewrite>
  <allowedServerVariables>
    <add name="HTTP_X_ORIGINAL_ACCEPT_ENCODING" />
    <add name="HTTP_ACCEPT_ENCODING" />
    <add name="HTTP_X_FORWARDED_PROTO" />
    <add name="HTTP_X_FORWARDED_HOST" />
    <add name="HTTP_X_REAL_IP" />
    <add name="HTTP_X_FORWARDED_FOR" />
  </allowedServerVariables>
</rewrite>
```

Or run once (admin PowerShell):

```powershell
$vars = @(
  'HTTP_X_ORIGINAL_ACCEPT_ENCODING',
  'HTTP_ACCEPT_ENCODING',
  'HTTP_X_FORWARDED_PROTO',
  'HTTP_X_FORWARDED_HOST',
  'HTTP_X_REAL_IP',
  'HTTP_X_FORWARDED_FOR'
)
foreach ($v in $vars) {
  Add-WebConfigurationProperty -pspath 'MACHINE/WEBROOT/APPHOST' `
    -filter "system.webServer/rewrite/allowedServerVariables" `
    -name "." -value @{name=$v} -ErrorAction SilentlyContinue
}
iisreset /noforce
```

### 4. Deploy web.config

```text
C:\inetpub\speedtest.tcenter.kg\web.config
```

Copy from `iis/speedtest.tcenter.kg.web.config`.

### 5. Verify backend from IIS server

```powershell
Invoke-WebRequest -Uri http://192.168.120.2:8095/health -UseBasicParsing
# Expected: {"status":"ok"}
```

If this fails: check Windows Firewall on **192.168.120.2** (allow TCP 8095 from 192.168.120.3).

### 6. ARR timeout (speed tests)

IIS Manager -> Server -> Application Request Routing Cache ->
Server Proxy Settings -> **Time-out (seconds): 120**

## Troubleshooting 500

| Symptom | Cause | Fix |
|---------|-------|-----|
| 500 immediately, no backend log | `allowedServerVariables` missing | Step 3 above |
| 500, config error 0x8007000d | URL Rewrite or ARR not installed | Step 1 |
| 500.52 / rewrite error | Disallowed server variable name | Step 3, exact names |
| 502.3 / 502.5 | Backend unreachable | Step 5, firewall, Docker port |
| Site works on :8095 but not via IIS | CORS | `ALLOWED_ORIGINS=https://speedtest.tcenter.kg` in `.env` |

### Minimal web.config (connectivity test)

If 500 persists, temporarily replace rules with this (no `serverVariables`):

```xml
<rule name="ReverseProxyToSpeedtest" stopProcessing="true">
  <match url="(.*)" />
  <action type="Rewrite" url="http://192.168.120.2:8095/{R:1}" />
</rule>
```

If this works, the problem is **allowedServerVariables** (step 3).

### IIS logs

```text
%SystemDrive%\inetpub\logs\LogFiles\W3SVC<site-id>\
C:\inetpub\logs\FailedReqLogFiles\
```

Enable Failed Request Tracing for status 500 on the site for exact rewrite error text.
