# UniFi Network Integration API 11.1.69

Generated from the console's own OpenAPI spec ([spec/network-11.1.69.json](spec/network-11.1.69.json), prose removed).
Paths are the full URI path after `https://{console}`. The spec and UniFi docs omit the `/proxy/network/integration` prefix. See [README.md](README.md) for auth, errors and **where reality differs**.

`?` marks an optional field. Capitalised or camelCase type names are defined under [Types](#types).

## Endpoints

| Method | Path | Purpose |
|---|---|---|
| GET | `/proxy/network/integration/v1/info` | Get Application Info |
| GET | `/proxy/network/integration/v1/sites` | List Local Sites |
| GET | `/proxy/network/integration/v1/sites/{siteId}/devices` | List Adopted Devices |
| POST | `/proxy/network/integration/v1/sites/{siteId}/devices` | Adopt Devices |
| POST | `/proxy/network/integration/v1/sites/{siteId}/devices/{deviceId}/interfaces/ports/{portIdx}/actions` | Execute Port Action |
| POST | `/proxy/network/integration/v1/sites/{siteId}/devices/{deviceId}/actions` | Execute Adopted Device Action |
| GET | `/proxy/network/integration/v1/sites/{siteId}/devices/{deviceId}` | Get Adopted Device Details |
| DELETE | `/proxy/network/integration/v1/sites/{siteId}/devices/{deviceId}` | Remove (Unadopt) Device |
| GET | `/proxy/network/integration/v1/sites/{siteId}/devices/{deviceId}/statistics/latest` | Get Latest Adopted Device Statistics |
| GET | `/proxy/network/integration/v1/pending-devices` | List Devices Pending Adoption |
| POST | `/proxy/network/integration/v1/sites/{siteId}/clients/{clientId}/actions` | Execute Client Action |
| GET | `/proxy/network/integration/v1/sites/{siteId}/clients` | List Connected Clients |
| GET | `/proxy/network/integration/v1/sites/{siteId}/clients/{clientId}` | Get Connected Client Details |
| GET | `/proxy/network/integration/v1/sites/{siteId}/networks/{networkId}` | Get Network Details |
| PUT | `/proxy/network/integration/v1/sites/{siteId}/networks/{networkId}` | Update Network |
| DELETE | `/proxy/network/integration/v1/sites/{siteId}/networks/{networkId}` | Delete Network |
| GET | `/proxy/network/integration/v1/sites/{siteId}/networks` | List Networks |
| POST | `/proxy/network/integration/v1/sites/{siteId}/networks` | Create Network |
| GET | `/proxy/network/integration/v1/sites/{siteId}/networks/{networkId}/references` | Get Network References |
| GET | `/proxy/network/integration/v1/sites/{siteId}/wifi/broadcasts/{wifiBroadcastId}` | Get Wifi Broadcast Details |
| PUT | `/proxy/network/integration/v1/sites/{siteId}/wifi/broadcasts/{wifiBroadcastId}` | Update Wifi Broadcast |
| DELETE | `/proxy/network/integration/v1/sites/{siteId}/wifi/broadcasts/{wifiBroadcastId}` | Delete Wifi Broadcast |
| GET | `/proxy/network/integration/v1/sites/{siteId}/wifi/broadcasts` | List Wifi Broadcasts |
| POST | `/proxy/network/integration/v1/sites/{siteId}/wifi/broadcasts` | Create Wifi Broadcast |
| GET | `/proxy/network/integration/v1/sites/{siteId}/hotspot/vouchers` | List Vouchers |
| POST | `/proxy/network/integration/v1/sites/{siteId}/hotspot/vouchers` | Generate Vouchers |
| DELETE | `/proxy/network/integration/v1/sites/{siteId}/hotspot/vouchers` | Delete Vouchers |
| POST | `/proxy/network/integration/v1/sites/{siteId}/hotspot/guests/{guestId}/personal-wifi-password` | Issue Personal WiFi Password |
| DELETE | `/proxy/network/integration/v1/sites/{siteId}/hotspot/guests/{guestId}/personal-wifi-password` | Revoke Personal WiFi Password |
| GET | `/proxy/network/integration/v1/sites/{siteId}/hotspot/vouchers/{voucherId}` | Get Voucher Details |
| DELETE | `/proxy/network/integration/v1/sites/{siteId}/hotspot/vouchers/{voucherId}` | Delete Voucher |
| GET | `/proxy/network/integration/v1/sites/{siteId}/hotspot/guests` | List Hotspot Guests |
| DELETE | `/proxy/network/integration/v1/sites/{siteId}/hotspot/guests` | End Hotspot Guest Access by Filter |
| GET | `/proxy/network/integration/v1/sites/{siteId}/hotspot/guests/{guestId}` | Get Hotspot Guest Details |
| DELETE | `/proxy/network/integration/v1/sites/{siteId}/hotspot/guests/{guestId}` | End Hotspot Guest Access |
| GET | `/proxy/network/integration/v1/sites/{siteId}/firewall/zones/{firewallZoneId}` | Get Firewall Zone |
| PUT | `/proxy/network/integration/v1/sites/{siteId}/firewall/zones/{firewallZoneId}` | Update Firewall Zone |
| DELETE | `/proxy/network/integration/v1/sites/{siteId}/firewall/zones/{firewallZoneId}` | Delete Custom Firewall Zone |
| GET | `/proxy/network/integration/v1/sites/{siteId}/firewall/policies/{firewallPolicyId}` | Get Firewall Policy |
| PUT | `/proxy/network/integration/v1/sites/{siteId}/firewall/policies/{firewallPolicyId}` | Update Firewall Policy |
| DELETE | `/proxy/network/integration/v1/sites/{siteId}/firewall/policies/{firewallPolicyId}` | Delete Firewall Policy |
| PATCH | `/proxy/network/integration/v1/sites/{siteId}/firewall/policies/{firewallPolicyId}` | Patch Firewall Policy |
| GET | `/proxy/network/integration/v1/sites/{siteId}/firewall/policies/ordering` | Get User-Defined Firewall Policy Ordering |
| PUT | `/proxy/network/integration/v1/sites/{siteId}/firewall/policies/ordering` | Reorder User-Defined Firewall Policies |
| GET | `/proxy/network/integration/v1/sites/{siteId}/firewall/zones` | List Firewall Zones |
| POST | `/proxy/network/integration/v1/sites/{siteId}/firewall/zones` | Create Custom Firewall Zone |
| GET | `/proxy/network/integration/v1/sites/{siteId}/firewall/policies` | List Firewall Policies |
| POST | `/proxy/network/integration/v1/sites/{siteId}/firewall/policies` | Create Firewall Policy |
| GET | `/proxy/network/integration/v1/sites/{siteId}/acl-rules/{aclRuleId}` | Get ACL Rule |
| PUT | `/proxy/network/integration/v1/sites/{siteId}/acl-rules/{aclRuleId}` | Update ACL Rule |
| DELETE | `/proxy/network/integration/v1/sites/{siteId}/acl-rules/{aclRuleId}` | Delete ACL Rule |
| GET | `/proxy/network/integration/v1/sites/{siteId}/acl-rules/ordering` | Get User-Defined ACL Rule Ordering |
| PUT | `/proxy/network/integration/v1/sites/{siteId}/acl-rules/ordering` | Reorder User-Defined ACL Rules |
| GET | `/proxy/network/integration/v1/sites/{siteId}/acl-rules` | List ACL Rules |
| POST | `/proxy/network/integration/v1/sites/{siteId}/acl-rules` | Create ACL Rule |
| GET | `/proxy/network/integration/v1/sites/{siteId}/switching/switch-stacks` | List Switch Stacks |
| GET | `/proxy/network/integration/v1/sites/{siteId}/switching/switch-stacks/{switchStackId}` | Get Switch Stack |
| GET | `/proxy/network/integration/v1/sites/{siteId}/switching/mc-lag-domains` | List MC-LAG Domains |
| GET | `/proxy/network/integration/v1/sites/{siteId}/switching/mc-lag-domains/{mcLagDomainId}` | Get MC-LAG Domain |
| GET | `/proxy/network/integration/v1/sites/{siteId}/switching/lags` | List LAGs |
| GET | `/proxy/network/integration/v1/sites/{siteId}/switching/lags/{lagId}` | Get LAG Details |
| GET | `/proxy/network/integration/v1/sites/{siteId}/dns/policies/{dnsPolicyId}` | Get DNS Policy |
| PUT | `/proxy/network/integration/v1/sites/{siteId}/dns/policies/{dnsPolicyId}` | Update DNS Policy |
| DELETE | `/proxy/network/integration/v1/sites/{siteId}/dns/policies/{dnsPolicyId}` | Delete DNS Policy |
| GET | `/proxy/network/integration/v1/sites/{siteId}/dns/policies` | List DNS Policies |
| POST | `/proxy/network/integration/v1/sites/{siteId}/dns/policies` | Create DNS Policy |
| GET | `/proxy/network/integration/v1/sites/{siteId}/traffic-matching-lists/{trafficMatchingListId}` | Get Traffic Matching List |
| PUT | `/proxy/network/integration/v1/sites/{siteId}/traffic-matching-lists/{trafficMatchingListId}` | Update Traffic Matching List |
| DELETE | `/proxy/network/integration/v1/sites/{siteId}/traffic-matching-lists/{trafficMatchingListId}` | Delete Traffic Matching List |
| GET | `/proxy/network/integration/v1/sites/{siteId}/traffic-matching-lists` | List Traffic Matching Lists |
| POST | `/proxy/network/integration/v1/sites/{siteId}/traffic-matching-lists` | Create Traffic Matching List |
| GET | `/proxy/network/integration/v1/sites/{siteId}/wans` | List WAN Interfaces |
| GET | `/proxy/network/integration/v1/sites/{siteId}/vpn/site-to-site-tunnels` | List Site-To-Site VPN Tunnels |
| GET | `/proxy/network/integration/v1/sites/{siteId}/vpn/servers` | List VPN Servers |
| GET | `/proxy/network/integration/v1/sites/{siteId}/radius/profiles` | List Radius Profiles |
| GET | `/proxy/network/integration/v1/sites/{siteId}/device-tags` | List Device Tags |
| GET | `/proxy/network/integration/v1/dpi/categories` | List DPI Application Categories |
| GET | `/proxy/network/integration/v1/dpi/applications` | List DPI Applications |
| GET | `/proxy/network/integration/v1/countries` | List Countries |

## Application Info

### GET /proxy/network/integration/v1/info

Response 200 (application/json):

```ts
Application info
```

## Sites

### GET /proxy/network/integration/v1/sites

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`

Filterable: `id` (UUID), `internalReference` (STRING), `name` (STRING)

Response 200 (application/json):

```ts
Site overview page
```

## UniFi Devices

### GET /proxy/network/integration/v1/sites/{siteId}/devices

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `id` (UUID), `macAddress` (STRING), `ipAddress` (STRING), `name` (STRING), `model` (STRING), `state` (STRING), `supported` (BOOLEAN), `firmwareVersion` (STRING), `firmwareUpdatable` (BOOLEAN), `features` (SET(STRING)), `interfaces` (SET(STRING))

Response 200 (application/json):

```ts
Adopted device overview page
```

### POST /proxy/network/integration/v1/sites/{siteId}/devices

Parameters:
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
IntegrationDeviceAdoptionRequestDto
```

Response 200 (application/json):

```ts
Adopted device details
```

### POST /proxy/network/integration/v1/sites/{siteId}/devices/{deviceId}/interfaces/ports/{portIdx}/actions

Parameters:
- `portIdx` (path, required): `integer<int32>`
- `siteId` (path, required): `string<uuid>`
- `deviceId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Port action request
```

Response 200: no body

### POST /proxy/network/integration/v1/sites/{siteId}/devices/{deviceId}/actions

Parameters:
- `siteId` (path, required): `string<uuid>`
- `deviceId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Device action request
```

Response 200: no body

### GET /proxy/network/integration/v1/sites/{siteId}/devices/{deviceId}

Parameters:
- `siteId` (path, required): `string<uuid>`
- `deviceId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
Adopted device details
```

### DELETE /proxy/network/integration/v1/sites/{siteId}/devices/{deviceId}

Parameters:
- `siteId` (path, required): `string<uuid>`
- `deviceId` (path, required): `string<uuid>`

Response 200: no body

### GET /proxy/network/integration/v1/sites/{siteId}/devices/{deviceId}/statistics/latest

Parameters:
- `siteId` (path, required): `string<uuid>`
- `deviceId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
Latest statistics for a device
```

### GET /proxy/network/integration/v1/pending-devices

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`

Filterable: `macAddress` (STRING), `ipAddress` (STRING), `model` (STRING), `state` (STRING), `supported` (BOOLEAN), `firmwareVersion` (STRING), `firmwareUpdatable` (BOOLEAN), `features` (SET(STRING))

Response 200 (application/json):

```ts
Device pending adoption page
```

## Clients

### POST /proxy/network/integration/v1/sites/{siteId}/clients/{clientId}/actions

Parameters:
- `clientId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Client action request
```

Response 200 (application/json):

```ts
Client action response
```

### GET /proxy/network/integration/v1/sites/{siteId}/clients

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `id` (UUID), `type` (STRING), `macAddress` (STRING), `ipAddress` (STRING), `connectedAt` (TIMESTAMP), `access.type` (STRING), `access.authorized` (BOOLEAN)

Response 200 (application/json):

```ts
Client overview page
```

### GET /proxy/network/integration/v1/sites/{siteId}/clients/{clientId}

Parameters:
- `clientId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
Client details
```

## Networks

### GET /proxy/network/integration/v1/sites/{siteId}/networks/{networkId}

Parameters:
- `networkId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
Network details
```

### PUT /proxy/network/integration/v1/sites/{siteId}/networks/{networkId}

Parameters:
- `networkId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Create or update Network
```

Response 200 (application/json):

```ts
Network details
```

### DELETE /proxy/network/integration/v1/sites/{siteId}/networks/{networkId}

Parameters:
- `networkId` (path, required): `string<uuid>`
- `force` (query): `boolean (default=False)`
- `siteId` (path, required): `string<uuid>`

Response 200: no body

### GET /proxy/network/integration/v1/sites/{siteId}/networks

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `management` (STRING), `id` (UUID), `name` (STRING), `enabled` (BOOLEAN), `vlanId` (INTEGER), `deviceId` (UUID), `metadata.origin` (STRING)

Response 200 (application/json):

```ts
Network overview page
```

### POST /proxy/network/integration/v1/sites/{siteId}/networks

Parameters:
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Create or update Network
```

Response 201 (application/json):

```ts
Network details
```

### GET /proxy/network/integration/v1/sites/{siteId}/networks/{networkId}/references

Parameters:
- `networkId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
Network references
```

## WiFi Broadcasts

### GET /proxy/network/integration/v1/sites/{siteId}/wifi/broadcasts/{wifiBroadcastId}

Parameters:
- `wifiBroadcastId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
Wifi broadcast details
```

### PUT /proxy/network/integration/v1/sites/{siteId}/wifi/broadcasts/{wifiBroadcastId}

Parameters:
- `wifiBroadcastId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Wifi broadcast create or update
```

Response 200 (application/json):

```ts
Wifi broadcast details
```

### DELETE /proxy/network/integration/v1/sites/{siteId}/wifi/broadcasts/{wifiBroadcastId}

Parameters:
- `wifiBroadcastId` (path, required): `string<uuid>`
- `force` (query): `boolean (default=False)`
- `siteId` (path, required): `string<uuid>`

Response 200: no body

### GET /proxy/network/integration/v1/sites/{siteId}/wifi/broadcasts

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `type` (STRING), `id` (UUID), `enabled` (BOOLEAN), `name` (STRING), `broadcastingFrequenciesGHz` (SET(DECIMAL)), `metadata.origin` (STRING), `network.type` (STRING), `network.networkId` (UUID), `securityConfiguration.type` (STRING), `broadcastingDeviceFilter.type` (STRING), `broadcastingDeviceFilter.deviceIds` (SET(UUID)), `broadcastingDeviceFilter.deviceTagIds` (SET(UUID)), `hotspotConfiguration.type` (STRING)

Response 200 (application/json):

```ts
IntegrationWifiBroadcastPageDto
```

### POST /proxy/network/integration/v1/sites/{siteId}/wifi/broadcasts

Parameters:
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Wifi broadcast create or update
```

Response 201 (application/json):

```ts
Wifi broadcast details
```

## Hotspot

### GET /proxy/network/integration/v1/sites/{siteId}/hotspot/vouchers

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=1000, default=100)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `id` (UUID), `createdAt` (TIMESTAMP), `name` (STRING), `code` (STRING), `authorizedGuestLimit` (INTEGER), `authorizedGuestCount` (INTEGER), `activatedAt` (TIMESTAMP), `expiresAt` (TIMESTAMP), `expired` (BOOLEAN), `timeLimitMinutes` (INTEGER), `dataUsageLimitMBytes` (INTEGER), `rxRateLimitKbps` (INTEGER), `txRateLimitKbps` (INTEGER)

Response 200 (application/json):

```ts
Hotspot voucher detail page
```

### POST /proxy/network/integration/v1/sites/{siteId}/hotspot/vouchers

Parameters:
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Hotspot voucher creation request
```

Response 201 (application/json):

```ts
IntegrationVoucherCreationResultDto
```

### DELETE /proxy/network/integration/v1/sites/{siteId}/hotspot/vouchers

Parameters:
- `filter` (query, required): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `id` (UUID), `createdAt` (TIMESTAMP), `name` (STRING), `code` (STRING), `authorizedGuestLimit` (INTEGER), `authorizedGuestCount` (INTEGER), `activatedAt` (TIMESTAMP), `expiresAt` (TIMESTAMP), `expired` (BOOLEAN), `timeLimitMinutes` (INTEGER), `dataUsageLimitMBytes` (INTEGER), `rxRateLimitKbps` (INTEGER), `txRateLimitKbps` (INTEGER)

Response 200 (application/json):

```ts
Voucher deletion results
```

### POST /proxy/network/integration/v1/sites/{siteId}/hotspot/guests/{guestId}/personal-wifi-password

Parameters:
- `guestId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 201 (application/json):

```ts
Hotspot guest personal WiFi password
```

### DELETE /proxy/network/integration/v1/sites/{siteId}/hotspot/guests/{guestId}/personal-wifi-password

Parameters:
- `guestId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200: no body

### GET /proxy/network/integration/v1/sites/{siteId}/hotspot/vouchers/{voucherId}

Parameters:
- `voucherId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
Hotspot voucher details
```

### DELETE /proxy/network/integration/v1/sites/{siteId}/hotspot/vouchers/{voucherId}

Parameters:
- `voucherId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
Voucher deletion results
```

### GET /proxy/network/integration/v1/sites/{siteId}/hotspot/guests

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `id` (UUID), `macAddress` (STRING), `authorization.authorizedAt` (TIMESTAMP), `authorization.expiresAt` (TIMESTAMP), `authorization.voucherId` (UUID), `guestDetails.roomNumber` (STRING)

Response 200 (application/json):

```ts
Hotspot guest page
```

### DELETE /proxy/network/integration/v1/sites/{siteId}/hotspot/guests

Parameters:
- `filter` (query, required): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `id` (UUID), `macAddress` (STRING), `authorization.authorizedAt` (TIMESTAMP), `authorization.expiresAt` (TIMESTAMP), `authorization.voucherId` (UUID), `guestDetails.roomNumber` (STRING)

Response 200 (application/json):

```ts
Hotspot guest unauthorization result
```

### GET /proxy/network/integration/v1/sites/{siteId}/hotspot/guests/{guestId}

Parameters:
- `guestId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
Hotspot guest
```

### DELETE /proxy/network/integration/v1/sites/{siteId}/hotspot/guests/{guestId}

Parameters:
- `guestId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
Hotspot guest unauthorization result
```

## Firewall

### GET /proxy/network/integration/v1/sites/{siteId}/firewall/zones/{firewallZoneId}

Parameters:
- `firewallZoneId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
Firewall zone
```

### PUT /proxy/network/integration/v1/sites/{siteId}/firewall/zones/{firewallZoneId}

Parameters:
- `firewallZoneId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Create or update firewall zone
```

Response 200 (application/json):

```ts
Firewall zone
```

### DELETE /proxy/network/integration/v1/sites/{siteId}/firewall/zones/{firewallZoneId}

Parameters:
- `firewallZoneId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200: no body

### GET /proxy/network/integration/v1/sites/{siteId}/firewall/policies/{firewallPolicyId}

Parameters:
- `firewallPolicyId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
Firewall policy
```

### PUT /proxy/network/integration/v1/sites/{siteId}/firewall/policies/{firewallPolicyId}

Parameters:
- `firewallPolicyId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Create or update firewall policy
```

Response 200 (application/json):

```ts
Firewall policy
```

### DELETE /proxy/network/integration/v1/sites/{siteId}/firewall/policies/{firewallPolicyId}

Parameters:
- `firewallPolicyId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200: no body

### PATCH /proxy/network/integration/v1/sites/{siteId}/firewall/policies/{firewallPolicyId}

Parameters:
- `firewallPolicyId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Patch firewall policy
```

Response 200 (application/json):

```ts
Firewall policy
```

### GET /proxy/network/integration/v1/sites/{siteId}/firewall/policies/ordering

Parameters:
- `sourceFirewallZoneId` (query, required): `string<uuid>`
- `destinationFirewallZoneId` (query, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
IntegrationFirewallPolicyOrderingDto
```

### PUT /proxy/network/integration/v1/sites/{siteId}/firewall/policies/ordering

Parameters:
- `sourceFirewallZoneId` (query, required): `string<uuid>`
- `destinationFirewallZoneId` (query, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
IntegrationFirewallPolicyOrderingDto
```

Response 200 (application/json):

```ts
IntegrationFirewallPolicyOrderingDto
```

### GET /proxy/network/integration/v1/sites/{siteId}/firewall/zones

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `id` (UUID), `name` (STRING), `metadata.origin` (STRING), `metadata.configurable` (BOOLEAN)

Response 200 (application/json):

```ts
Firewall zones page
```

### POST /proxy/network/integration/v1/sites/{siteId}/firewall/zones

Parameters:
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Create or update firewall zone
```

Response 201 (application/json):

```ts
Firewall zone
```

### GET /proxy/network/integration/v1/sites/{siteId}/firewall/policies

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `id` (UUID), `name` (STRING), `source.zoneId` (UUID), `destination.zoneId` (UUID), `metadata.origin` (STRING)

Response 200 (application/json):

```ts
Firewall policy page
```

### POST /proxy/network/integration/v1/sites/{siteId}/firewall/policies

Parameters:
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Create or update firewall policy
```

Response 201 (application/json):

```ts
Firewall policy
```

## Access Control (ACL Rules)

### GET /proxy/network/integration/v1/sites/{siteId}/acl-rules/{aclRuleId}

Parameters:
- `aclRuleId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
ACL rule
```

### PUT /proxy/network/integration/v1/sites/{siteId}/acl-rules/{aclRuleId}

Parameters:
- `aclRuleId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
ACL rule update
```

Response 200 (application/json):

```ts
ACL rule
```

### DELETE /proxy/network/integration/v1/sites/{siteId}/acl-rules/{aclRuleId}

Parameters:
- `aclRuleId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200: no body

### GET /proxy/network/integration/v1/sites/{siteId}/acl-rules/ordering

Parameters:
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
ACL rule ordering
```

### PUT /proxy/network/integration/v1/sites/{siteId}/acl-rules/ordering

Parameters:
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
ACL rule ordering
```

Response 200 (application/json):

```ts
ACL rule ordering
```

### GET /proxy/network/integration/v1/sites/{siteId}/acl-rules

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `type` (STRING), `id` (UUID), `enabled` (BOOLEAN), `name` (STRING), `description` (STRING), `action` (STRING), `index` (INTEGER), `protocolFilter` (SET(STRING)), `networkId` (UUID), `enforcingDeviceFilter.deviceIds` (SET(UUID)), `metadata.origin` (STRING), `sourceFilter.type` (STRING), `sourceFilter.ipAddressesOrSubnets` (SET(STRING)), `sourceFilter.portFilter` (SET(INTEGER)), `sourceFilter.networkIds` (SET(UUID)), `sourceFilter.macAddresses` (SET(STRING)), `sourceFilter.prefixLength` (INTEGER), `destinationFilter.type` (STRING), `destinationFilter.ipAddressesOrSubnets` (SET(STRING)), `destinationFilter.portFilter` (SET(INTEGER)), `destinationFilter.networkIds` (SET(UUID)), `destinationFilter.macAddresses` (SET(STRING)), `destinationFilter.prefixLength` (INTEGER)

Response 200 (application/json):

```ts
IntegrationAclRulePageDto
```

### POST /proxy/network/integration/v1/sites/{siteId}/acl-rules

Parameters:
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
ACL rule update
```

Response 201 (application/json):

```ts
ACL rule
```

## Switching

### GET /proxy/network/integration/v1/sites/{siteId}/switching/switch-stacks

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `id` (UUID), `name` (STRING), `units.id` (SET(INTEGER)), `units.macAddress` (SET(STRING)), `metadata.origin` (STRING)

Response 200 (application/json):

```ts
IntegrationSwitchStackDtoPageDto
```

### GET /proxy/network/integration/v1/sites/{siteId}/switching/switch-stacks/{switchStackId}

Parameters:
- `switchStackId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
IntegrationSwitchStackDto
```

### GET /proxy/network/integration/v1/sites/{siteId}/switching/mc-lag-domains

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `id` (UUID), `name` (STRING), `peers.deviceId` (SET(UUID)), `metadata.origin` (STRING)

Response 200 (application/json):

```ts
IntegrationMcLagDomainDtoPageDto
```

### GET /proxy/network/integration/v1/sites/{siteId}/switching/mc-lag-domains/{mcLagDomainId}

Parameters:
- `mcLagDomainId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
IntegrationMcLagDomainDto
```

### GET /proxy/network/integration/v1/sites/{siteId}/switching/lags

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `id` (UUID), `type` (STRING), `switchStackId` (UUID), `mcLagDomainId` (UUID), `members.deviceId` (SET(UUID)), `members.portIdxs` (SET(INTEGER)), `metadata.origin` (STRING)

Response 200 (application/json):

```ts
IntegrationLagPageDto
```

### GET /proxy/network/integration/v1/sites/{siteId}/switching/lags/{lagId}

Parameters:
- `lagId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
LAG details
```

## DNS Policies

### GET /proxy/network/integration/v1/sites/{siteId}/dns/policies/{dnsPolicyId}

Parameters:
- `dnsPolicyId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
DNS policy
```

### PUT /proxy/network/integration/v1/sites/{siteId}/dns/policies/{dnsPolicyId}

Parameters:
- `dnsPolicyId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Create or update DNS policy
```

Response 200 (application/json):

```ts
DNS policy
```

### DELETE /proxy/network/integration/v1/sites/{siteId}/dns/policies/{dnsPolicyId}

Parameters:
- `dnsPolicyId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200: no body

### GET /proxy/network/integration/v1/sites/{siteId}/dns/policies

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `type` (STRING), `id` (UUID), `enabled` (BOOLEAN), `domain` (STRING), `ipv4Address` (STRING), `ipv6Address` (STRING), `targetDomain` (STRING), `mailServerDomain` (STRING), `text` (STRING), `serverDomain` (STRING), `ipAddress` (STRING), `ttlSeconds` (INTEGER), `priority` (INTEGER), `service` (STRING), `protocol` (STRING), `port` (INTEGER), `weight` (INTEGER)

Response 200 (application/json):

```ts
IntegrationDnsPolicyPageDto
```

### POST /proxy/network/integration/v1/sites/{siteId}/dns/policies

Parameters:
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Create or update DNS policy
```

Response 201 (application/json):

```ts
DNS policy
```

## Traffic Matching Lists

### GET /proxy/network/integration/v1/sites/{siteId}/traffic-matching-lists/{trafficMatchingListId}

Parameters:
- `trafficMatchingListId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
Traffic matching list
```

### PUT /proxy/network/integration/v1/sites/{siteId}/traffic-matching-lists/{trafficMatchingListId}

Parameters:
- `trafficMatchingListId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Create or update traffic matching list
```

Response 200 (application/json):

```ts
Traffic matching list
```

### DELETE /proxy/network/integration/v1/sites/{siteId}/traffic-matching-lists/{trafficMatchingListId}

Parameters:
- `trafficMatchingListId` (path, required): `string<uuid>`
- `siteId` (path, required): `string<uuid>`

Response 200: no body

### GET /proxy/network/integration/v1/sites/{siteId}/traffic-matching-lists

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `id` (UUID), `name` (STRING)

Response 200 (application/json):

```ts
Traffic matching lists page
```

### POST /proxy/network/integration/v1/sites/{siteId}/traffic-matching-lists

Parameters:
- `siteId` (path, required): `string<uuid>`

Request body (application/json):

```ts
Create or update traffic matching list
```

Response 201 (application/json):

```ts
Traffic matching list
```

## Supporting Resources

### GET /proxy/network/integration/v1/sites/{siteId}/wans

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `siteId` (path, required): `string<uuid>`

Response 200 (application/json):

```ts
WAN overview page
```

### GET /proxy/network/integration/v1/sites/{siteId}/vpn/site-to-site-tunnels

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `type` (STRING), `id` (UUID), `name` (STRING), `metadata.origin` (STRING), `metadata.source` (STRING)

Response 200 (application/json):

```ts
IntegrationSiteToSiteVpnTunnelOverviewPageDto
```

### GET /proxy/network/integration/v1/sites/{siteId}/vpn/servers

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `type` (STRING), `id` (UUID), `name` (STRING), `enabled` (BOOLEAN), `metadata.origin` (STRING)

Response 200 (application/json):

```ts
IntegrationVpnServerOverviewPageDto
```

### GET /proxy/network/integration/v1/sites/{siteId}/radius/profiles

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`
- `siteId` (path, required): `string<uuid>`

Filterable: `id` (UUID), `name` (STRING), `metadata.origin` (STRING)

Response 200 (application/json):

```ts
Radius Profile Overview Page
```

### GET /proxy/network/integration/v1/sites/{siteId}/device-tags

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `FilterExpression`
- `siteId` (path, required): `string<uuid>`

Filterable: `id` (UUID), `name` (STRING), `deviceIds` (SET(UUID))

Response 200 (application/json):

```ts
IntegrationDeviceTagPageDto
```

### GET /proxy/network/integration/v1/dpi/categories

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`

Filterable: `id` (INTEGER), `name` (STRING)

Response 200 (application/json):

```ts
DPI category page
```

### GET /proxy/network/integration/v1/dpi/applications

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`

Filterable: `id` (INTEGER), `name` (STRING)

Response 200 (application/json):

```ts
DPI application page
```

### GET /proxy/network/integration/v1/countries

Parameters:
- `offset` (query): `integer<int32> (min=0, default=0)`
- `limit` (query): `integer<int32> (min=0, max=200, default=25)`
- `filter` (query): `string`

Filterable: `code` (STRING), `name` (STRING)

Response 200 (application/json):

```ts
Country definition page
```

## Types

### Access point feature overview

```ts
any
```

### ACL rule

```ts
{
  type: string
  id: string<uuid>
  enabled: boolean
  name: string (minLen=1)
  description?: string
  action: "ALLOW" | "BLOCK"
  enforcingDeviceFilter?: ACL rule device filter
  index: integer<int32> (min=0)
  sourceFilter?: any
  destinationFilter?: any
  metadata: User defined or derived entity metadata
}
// variants, chosen by "type":
//   "IPV4" -> IntegrationIpAclRuleDto
//   "MAC" -> IntegrationMacAclRuleDto
```

### ACL rule device filter

```ts
{
  type: string
}
// variants, chosen by "type":
//   "DEVICES" -> IntegrationAclRuleDevicesFilterDto
```

### ACL rule ordering

```ts
{
  orderedAclRuleIds: string<uuid>[]
}
```

### ACL rule update

```ts
{
  type: string
  enabled: boolean
  name: string (minLen=1)
  description?: string
  action: "ALLOW" | "BLOCK"
  enforcingDeviceFilter?: ACL rule device filter
  index?: integer<int32> (min=0)
  sourceFilter?: any
  destinationFilter?: any
}
// variants, chosen by "type":
//   "IPV4" -> IntegrationIpAclRuleCreateUpdateDto
//   "MAC" -> IntegrationMacAclRuleCreateUpdateDto
```

### ACL ruleObject

```ts
{
  type: string
  id: string<uuid>
  enabled: boolean
  name: string (minLen=1)
  description?: string
  action: "ALLOW" | "BLOCK"
  enforcingDeviceFilter?: ACL rule device filter
  index: integer<int32> (min=0)
  sourceFilter?: any
  destinationFilter?: any
  metadata: User defined or derived entity metadata
}
// variants, chosen by "type":
//   "IPV4" -> IntegrationIpAclRuleDto
//   "MAC" -> IntegrationMacAclRuleDto
```

### Address IPv4 matching

```ts
IPv4 matching & {
  value?: string
}
```

### Address IPv6 matching

```ts
IPv6 matching & {
  value?: string
}
```

### Address range IPv4 matching

```ts
IPv4 matching & {
  start?: string
  stop?: string
}
```

### Adopted device details

```ts
{
  id: string<uuid>
  macAddress: string
  ipAddress: string
  name: string
  model: string
  supported: boolean
  state: "ONLINE" | "OFFLINE" | "PENDING_ADOPTION" | "UPDATING" | "GETTING_READY" | "ADOPTING" | "DELETING" | "CONNECTION_INTERRUPTED" | "ISOLATED" | "U5G_INCORRECT_TOPOLOGY"
  firmwareVersion?: string
  firmwareUpdatable: boolean
  adoptedAt?: string<date-time>
  provisionedAt?: string<date-time>
  configurationId: string
  uplink?: Device uplink interface overview
  features: Device features
  interfaces: Device physical interfaces
}
```

### Adopted device overview

```ts
{
  id: string<uuid>
  macAddress: string
  ipAddress: string
  name: string
  model: string
  state: "ONLINE" | "OFFLINE" | "PENDING_ADOPTION" | "UPDATING" | "GETTING_READY" | "ADOPTING" | "DELETING" | "CONNECTION_INTERRUPTED" | "ISOLATED" | "U5G_INCORRECT_TOPOLOGY"
  supported: boolean
  firmwareVersion?: string
  firmwareUpdatable: boolean
  features: ("switching" | "accessPoint" | "gateway")[]
  interfaces: ("ports" | "radios")[]
}
```

### Adopted device overview page

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: Adopted device overview[]
}
```

### Application info

```ts
{
  applicationVersion: string
}
```

### Blackout schedule configuration per day

```ts
{
  type: string
  day: "SUN" | "MON" | "TUE" | "WED" | "THU" | "FRI" | "SAT"
}
// variants, chosen by "type":
//   "ALL_DAY" -> IntegrationWifiBlackoutScheduleConfigurationPerAllDayDto
//   "TIME_RANGE" -> IntegrationWifiBlackoutScheduleConfigurationPerDayWithTimeRangeDto
```

### Broadcasting device filter

```ts
{
  type: string
}
// variants, chosen by "type":
//   "DEVICES" -> IntegrationWifiDevicesFilterDto
//   "DEVICE_TAGS" -> IntegrationWifiDeviceTagsFilterDto
```

### Client access overview

```ts
any
```

### Client action request

```ts
{
  action: string
}
// variants, chosen by "action":
//   "AUTHORIZE_GUEST_ACCESS" -> Guest access authorization request
//   "UNAUTHORIZE_GUEST_ACCESS" -> Guest access unauthorization request
```

### Client action response

```ts
{
  action: string
}
// variants, chosen by "action":
//   "AUTHORIZE_GUEST_ACCESS" -> Guest access authorization response
//   "UNAUTHORIZE_GUEST_ACCESS" -> Guest access unauthorization response
```

### Client details

```ts
{
  type: string
  id: string<uuid>
  name: string
  connectedAt?: string<date-time>
  ipAddress?: string
  access: any
}
// variants, chosen by "type":
//   "WIRED" -> Wired client details
//   "WIRELESS" -> Wireless client details
//   "VPN" -> VPN client (connection) details
//   "TELEPORT" -> Teleport client (connection) details
```

### Client overview

```ts
{
  type: string
  id: string<uuid>
  name: string
  connectedAt?: string<date-time>
  ipAddress?: string
  access: Client access overview
}
// variants, chosen by "type":
//   "WIRED" -> Wired client overview
//   "WIRELESS" -> Wireless client overview
//   "VPN" -> VPN client (connection) overview
//   "TELEPORT" -> Teleport client (connection) overview
```

### Client overview page

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: Client overview[]
}
```

### Country Definition

```ts
{
  code: string
  name: string
}
```

### Country definition page

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: Country Definition[]
}
```

### Create or update DNS policy

```ts
{
  type: string
  enabled: boolean
}
// variants, chosen by "type":
//   "A_RECORD" -> IntegrationDnsARecordCreateUpdateDto
//   "AAAA_RECORD" -> IntegrationDnsAaaaRecordCreateUpdateDto
//   "CNAME_RECORD" -> IntegrationDnsCnameRecordCreateUpdateDto
//   "MX_RECORD" -> IntegrationDnsMxRecordCreateUpdateDto
//   "TXT_RECORD" -> IntegrationDnsTxtRecordCreateUpdateDto
//   "SRV_RECORD" -> IntegrationDnsSrvRecordCreateUpdateDto
//   "FORWARD_DOMAIN" -> IntegrationDnsForwardDomainPolicyCreateUpdateDto
```

### Create or update firewall policy

```ts
{
  enabled: boolean
  name: string (minLen=1)
  description?: string
  action: Firewall policy action
  source: Firewall policy source
  destination: Firewall policy destination
  ipProtocolScope: Firewall policy IP protocol scope
  connectionStateFilter?: ("NEW" | "INVALID" | "ESTABLISHED" | "RELATED")[]
  ipsecFilter?: "MATCH_ENCRYPTED" | "MATCH_NOT_ENCRYPTED"
  loggingEnabled: boolean
  reportFlowEnabled?: boolean
  schedule?: Firewall schedule
}
```

### Create or update firewall zone

```ts
{
  name: string
  networkIds: string<uuid>[]
}
```

### Create or update Network

```ts
{
  management: string
  name: string
  enabled: boolean
  vlanId: integer<int32> (min=1, max=4009)
  dhcpGuarding?: Network DHCP Guarding
}
// variants, chosen by "management":
//   "UNMANAGED" -> IntegrationUnmanagedNetworkCreateUpdateDto
//   "GATEWAY" -> IntegrationGatewayManagedNetworkCreateUpdateDto
//   "SWITCH" -> IntegrationSwitchManagedNetworkCreateUpdateDto
```

### Create or update traffic matching list

```ts
{
  type: string
  name: string (minLen=1)
}
// variants, chosen by "type":
//   "PORTS" -> IntegrationPortTrafficMatchingListCreateUpdateDto
//   "IPV4_ADDRESSES" -> IntegrationIpV4TrafficMatchingListCreateUpdateDto
//   "IPV6_ADDRESSES" -> IntegrationIpV6TrafficMatchingListCreateUpdateDto
```

### Default client access details

```ts
Local client access details & VPN client access details & Teleport client access details
```

### Default client access overview

```ts
Local client access overview & VPN client access overview & Teleport client access overview
```

### Derived entity metadata

```ts
Entity metadata
```

### Device action request

```ts
{
  action: string
}
// variants, chosen by "action":
//   "RESTART" -> Device restart request
```

### Device features

```ts
{
  switching?: Switching feature overview
  accessPoint?: Access point feature overview
}
```

### Device pending adoption

```ts
{
  macAddress: string
  ipAddress: string
  model: string
  state: "ONLINE" | "OFFLINE" | "PENDING_ADOPTION" | "UPDATING" | "GETTING_READY" | "ADOPTING" | "DELETING" | "CONNECTION_INTERRUPTED" | "ISOLATED" | "U5G_INCORRECT_TOPOLOGY"
  supported: boolean
  firmwareVersion?: string
  firmwareUpdatable: boolean
  features: ("switching" | "accessPoint" | "gateway")[]
  adoptionTargetSiteIds: string<uuid>[]
}
```

### Device pending adoption page

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: Device pending adoption[]
}
```

### Device physical interfaces

```ts
{
  ports?: Port overview[]
  radios?: Wireless radio overview[]
}
```

### Device restart request

```ts
Device action request
```

### Device tag

```ts
{
  id: string<uuid>
  name: string (minLen=1)
  deviceIds: string<uuid>[]
  metadata: User or orchestrated entity metadata
}
```

### Device uplink interface overview

```ts
{
  deviceId: string<uuid>
}
```

### DHCP Configuration for IPv6 Network

```ts
{
  ipAddressSuffixRange: IntegrationIpv6AddressSuffixRangeSelectorDto
  leaseTimeSeconds: integer<int32> (min=0, max=31536000)
}
```

### DNS assistance configuration

```ts
{
  mode: string
}
// variants, chosen by "mode":
//   "AUTO" -> IntegrationWifiDnsAssistanceAutoConfigurationDto
//   "MANUAL" -> IntegrationWifiDnsAssistanceManualConfigurationDto
```

### DNS policy

```ts
{
  type: string
  id: string<uuid>
  enabled: boolean
  metadata: User defined entity metadata
  domain?: string
}
// variants, chosen by "type":
//   "A_RECORD" -> IntegrationDnsARecordDto
//   "AAAA_RECORD" -> IntegrationDnsAaaaRecordDto
//   "CNAME_RECORD" -> IntegrationDnsCnameRecordDto
//   "MX_RECORD" -> IntegrationDnsMxRecordDto
//   "TXT_RECORD" -> IntegrationDnsTxtRecordDto
//   "SRV_RECORD" -> IntegrationDnsSrvRecordDto
//   "FORWARD_DOMAIN" -> IntegrationDnsForwardDomainPolicyDto
```

### DPI application

```ts
{
  id: integer<int32>
  name: string
}
```

### DPI application page

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: DPI application[]
}
```

### DPI category

```ts
{
  id: integer<int32>
  name: string
}
```

### DPI category page

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: DPI category[]
}
```

### Entity metadata

```ts
{
  origin: string
}
// variants, chosen by "origin":
//   "USER_DEFINED" -> User defined entity metadata
//   "SYSTEM_DEFINED" -> System defined entity metadata
//   "DERIVED" -> Derived entity metadata
//   "ORCHESTRATED" -> Orchestrated entity metadata
```

### FilterableEntity

```ts
{
  path?: FilterPath
  properties?: map<string, FilterableProperty>
  nestedEntities?: object
  name?: string
}
```

### FilterableProperty

```ts
{
  path?: FilterPath
  type?: FilterablePropertyType
  name?: string
}
```

### FilterablePropertyType

```ts
{
  allowedFunctions?: ("IS_NULL" | "IS_NOT_NULL" | "EQ" | "NE" | "GT" | "GE" | "LT" | "LE" | "LIKE" | "IN" | "NOT_IN" | "IS_EMPTY" | "CONTAINS" | "CONTAINS_ANY" | "CONTAINS_ALL" | "CONTAINS_EXACTLY")[]
  valueType?: "STRING" | "INTEGER" | "DECIMAL" | "UUID" | "TIMESTAMP" | "BOOLEAN"
  supportedFunctions?: ("IS_NULL" | "IS_NOT_NULL" | "EQ" | "NE" | "GT" | "GE" | "LT" | "LE" | "LIKE" | "IN" | "NOT_IN" | "IS_EMPTY" | "CONTAINS" | "CONTAINS_ANY" | "CONTAINS_ALL" | "CONTAINS_EXACTLY")[]
}
```

### FilterExpression

```ts
{
  entity?: FilterableEntity
}
```

### FilterPath

```ts
{
  name?: string
  parent?: any
  depth?: integer<int32>
  names?: string[]
}
```

### Firewall policy

```ts
{
  id: string<uuid>
  enabled: boolean
  name: string
  description?: string
  index: integer<int32>
  action: Firewall policy action
  source: Firewall policy source
  destination: Firewall policy destination
  ipProtocolScope: Firewall policy IP protocol scope
  connectionStateFilter?: ("NEW" | "INVALID" | "ESTABLISHED" | "RELATED")[]
  ipsecFilter?: "MATCH_ENCRYPTED" | "MATCH_NOT_ENCRYPTED"
  loggingEnabled: boolean
  reportFlowEnabled: boolean
  schedule?: Firewall schedule
  metadata: User or system defined or derived entity metadata
}
```

### Firewall policy action

```ts
{
  type: string
}
// variants, chosen by "type":
//   "ALLOW" -> IntegrationFirewallPolicyActionAllowDto
//   "BLOCK" -> IntegrationFirewallPolicyActionBlockDto
//   "REJECT" -> IntegrationFirewallPolicyActionRejectDto
```

### Firewall policy application category filter

```ts
{
  applicationCategoryIds: integer<int32>[]
}
```

### Firewall policy application filter

```ts
{
  applicationIds: integer<int32>[]
}
```

### Firewall policy destination

```ts
{
  zoneId: string<uuid>
  trafficFilter?: Firewall policy destination traffic filter
}
```

### Firewall policy destination traffic filter

```ts
{
  type: string
}
// variants, chosen by "type":
//   "PORT" -> IntegrationFirewallPolicyDestinationPortFilterDto
//   "NETWORK" -> IntegrationFirewallPolicyDestinationNetworkFilterDto
//   "IP_ADDRESS" -> IntegrationFirewallPolicyDestinationIpAddressFilterDto
//   "IPV6_IID" -> IntegrationFirewallPolicyDestinationIpv6IidFilterDto
//   "REGION" -> IntegrationFirewallPolicyDestinationRegionFilterDto
//   "VPN_SERVER" -> IntegrationFirewallPolicyDestinationVpnServerFilterDto
//   "SITE_TO_SITE_VPN_TUNNEL" -> IntegrationFirewallPolicyDestinationSiteToSiteVpnTunnelFilterDto
//   "DOMAIN" -> IntegrationFirewallPolicyDestinationDomainFilterDto
//   "APPLICATION" -> IntegrationFirewallPolicyDestinationApplicationFilterDto
//   "APPLICATION_CATEGORY" -> IntegrationFirewallPolicyDestinationApplicationCategoryFilterDto
```

### Firewall policy domain filter

```ts
{
  type: string
}
// variants, chosen by "type":
//   "DOMAINS" -> IntegrationFirewallPolicySpecificDomainFilterDto
```

### Firewall policy IP address filter

```ts
{
  type: string
  matchOpposite: boolean
}
// variants, chosen by "type":
//   "IP_ADDRESSES" -> IntegrationFirewallPolicySpecificIpAddressFilterDto
//   "TRAFFIC_MATCHING_LIST" -> IntegrationFirewallPolicyIpAddressTrafficMatchingListFilterDto
```

### Firewall policy IP protocol scope

```ts
{
  ipVersion: string
}
// variants, chosen by "ipVersion":
//   "IPV4" -> IntegrationFirewallPolicyIpv4ProtocolScopeDto
//   "IPV6" -> IntegrationFirewallPolicyIpv6ProtocolScopeDto
//   "IPV4_AND_IPV6" -> IntegrationFirewallPolicyIpv4AndIpv6ProtocolScopeDto
```

### Firewall policy IPv4 and IPv6 named protocol

```ts
{
  name: "ah" | "ax.25" | "dccp" | "ddp" | "egp" | "eigrp" | "encap" | "esp" | "etherip" | "fc" | "ggp" | "gre" | "hip" | "hmp" | "icmp" | "icmpv6" | "idpr-cmtp" | "idrp" | "igmp" | "igp" | "ip" | "ipcomp" | "ipencap" | "ipip" | "ipv6" | "ipv6-frag" | "ipv6-nonxt" | "ipv6-opts" | "ipv6-route" | "isis" | "iso-tp4" | "l2tp" | "manet" | "mobility-header" | "mpls-in-ip" | "ospf" | "pim" | "pup" | "rdp" | "rohc" | "rspf" | "rsvp" | "sctp" | "shim6" | "skip" | "st" | "tcp" | "tcp_udp" | "udp" | "udplite" | "vmtp" | "vrrp" | "wesp" | "xns-idp" | "xtp"
}
// variants, chosen by "name":
//   "AH" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "DCCP" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "EIGRP" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "ESP" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "GRE" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "IPCOMP" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "ISIS" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "L2TP" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "MANET" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "MOBILITY_HEADER" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "MPLS_IN_IP" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "OSPF" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "PIM" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "RSVP" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "SCTP" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "SHIM6" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "TCP" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "UDP" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
//   "VRRP" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto
```

### Firewall policy IPv4 and IPv6 protocol

```ts
{
  type: string
}
// variants, chosen by "type":
//   "NAMED_PROTOCOL" -> IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolFilterDto
//   "PROTOCOL_NUMBER" -> Firewall policy IPv4 and IPv6 protocol number
//   "PRESET" -> IntegrationFirewallPolicyIpv4AndIpv6ProtocolPresetFilterDto
```

### Firewall policy IPv4 and IPv6 protocol number

```ts
Firewall policy IPv4 and IPv6 protocol & {
  protocolNumber?: integer<int32> (min=0, max=255)
  matchOpposite?: boolean
}
```

### Firewall policy IPv4 and IPv6 protocol preset

```ts
{
  name: string
}
// variants, chosen by "name":
//   "TCP_UDP" -> IntegrationFirewallPolicyIpv4AndIpv6ProtocolPresetTcpUdpDto
```

### Firewall policy IPv4 named protocol

```ts
{
  name?: "ah" | "ax.25" | "dccp" | "ddp" | "egp" | "eigrp" | "encap" | "esp" | "etherip" | "fc" | "ggp" | "gre" | "hip" | "hmp" | "icmp" | "icmpv6" | "idpr-cmtp" | "idrp" | "igmp" | "igp" | "ip" | "ipcomp" | "ipencap" | "ipip" | "ipv6" | "ipv6-frag" | "ipv6-nonxt" | "ipv6-opts" | "ipv6-route" | "isis" | "iso-tp4" | "l2tp" | "manet" | "mobility-header" | "mpls-in-ip" | "ospf" | "pim" | "pup" | "rdp" | "rohc" | "rspf" | "rsvp" | "sctp" | "shim6" | "skip" | "st" | "tcp" | "tcp_udp" | "udp" | "udplite" | "vmtp" | "vrrp" | "wesp" | "xns-idp" | "xtp"
}
// variants, chosen by "name":
//   "ICMP" -> IntegrationFirewallPolicyIpv4NamedProtocolIcmpDto
//   "AH" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "AX_25" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "DCCP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "DDP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "EGP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "EIGRP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "ENCAP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "ESP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "ETHERIP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "FC" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "GGP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "GRE" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "HIP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "HMP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "IDPR_CMTP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "IDRP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "IGMP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "IGP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "IP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "IPCOMP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "IPENCAP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "IPIP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "ISIS" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "ISO_TP4" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "L2TP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "MANET" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "MOBILITY_HEADER" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "MPLS_IN_IP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "OSPF" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "PIM" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "PUP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "RDP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "ROHC" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "RSPF" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "RSVP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "SCTP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "SHIM6" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "SKIP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "ST" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "TCP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "UDP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "UDPLITE" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "VMTP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "VRRP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "WESP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "XNS_IDP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
//   "XTP" -> IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto
```

### Firewall policy IPv4 protocol

```ts
{
  type: string
}
// variants, chosen by "type":
//   "NAMED_PROTOCOL" -> IntegrationFirewallPolicyIpv4NamedProtocolFilterDto
//   "PROTOCOL_NUMBER" -> Firewall policy IPv4 protocol number
//   "PRESET" -> IntegrationFirewallPolicyIpv4ProtocolPresetFilterDto
```

### Firewall policy IPv4 protocol number

```ts
Firewall policy IPv6 protocol & {
  protocolNumber?: integer<int32> (min=0, max=255)
  matchOpposite?: boolean
}
```

### Firewall policy IPv4 protocol preset

```ts
{
  name: string
}
// variants, chosen by "name":
//   "TCP_UDP" -> IntegrationFirewallPolicyIpv4ProtocolPresetTcpUdpDto
```

### Firewall policy IPv6 interface identifier filter

```ts
{
  ipv6Iid: string (minLen=1)
  matchOpposite: boolean
}
```

### Firewall policy IPv6 named protocol

```ts
{
  name?: "ah" | "ax.25" | "dccp" | "ddp" | "egp" | "eigrp" | "encap" | "esp" | "etherip" | "fc" | "ggp" | "gre" | "hip" | "hmp" | "icmp" | "icmpv6" | "idpr-cmtp" | "idrp" | "igmp" | "igp" | "ip" | "ipcomp" | "ipencap" | "ipip" | "ipv6" | "ipv6-frag" | "ipv6-nonxt" | "ipv6-opts" | "ipv6-route" | "isis" | "iso-tp4" | "l2tp" | "manet" | "mobility-header" | "mpls-in-ip" | "ospf" | "pim" | "pup" | "rdp" | "rohc" | "rspf" | "rsvp" | "sctp" | "shim6" | "skip" | "st" | "tcp" | "tcp_udp" | "udp" | "udplite" | "vmtp" | "vrrp" | "wesp" | "xns-idp" | "xtp"
}
// variants, chosen by "name":
//   "ICMPV6" -> IntegrationFirewallPolicyIpv6NamedProtocolIcmpv6Dto
//   "AH" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "DCCP" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "EIGRP" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "ESP" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "GRE" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "IPCOMP" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "IPV6" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "IPV6_FRAG" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "IPV6_NONXT" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "IPV6_OPTS" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "IPV6_ROUTE" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "ISIS" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "L2TP" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "MANET" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "MOBILITY_HEADER" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "MPLS_IN_IP" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "OSPF" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "PIM" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "RSVP" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "SCTP" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "SHIM6" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "TCP" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "UDP" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
//   "VRRP" -> IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto
```

### Firewall policy IPv6 protocol

```ts
{
  type: string
}
// variants, chosen by "type":
//   "NAMED_PROTOCOL" -> IntegrationFirewallPolicyIpv6NamedProtocolFilterDto
//   "PROTOCOL_NUMBER" -> Firewall policy IPv4 protocol number
//   "PRESET" -> IntegrationFirewallPolicyIpv6ProtocolPresetFilterDto
```

### Firewall policy IPv6 protocol preset

```ts
{
  name: string
}
// variants, chosen by "name":
//   "TCP_UDP" -> IntegrationFirewallPolicyIpv6ProtocolPresetTcpUdpDto
```

### Firewall policy MAC address filter

```ts
{
  macAddresses: string[]
}
```

### Firewall policy network filter

```ts
{
  networkIds: string<uuid>[]
  matchOpposite: boolean
}
```

### Firewall policy page

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: Firewall policy[]
}
```

### Firewall policy port filter

```ts
{
  type: string
  matchOpposite: boolean
}
// variants, chosen by "type":
//   "PORTS" -> IntegrationFirewallPolicyPortValueFilterDto
//   "TRAFFIC_MATCHING_LIST" -> IntegrationFirewallPolicyPortReferenceFilterDto
```

### Firewall policy region filter

```ts
{
  regions: ("AD" | "AE" | "AF" | "AG" | "AI" | "AL" | "AM" | "AO" | "AQ" | "AR" | "AS" | "AT" | "AU" | "AW" | "AX" | "AZ" | "BA" | "BB" | "BD" | "BE" | "BF" | "BG" | "BH" | "BI" | "BJ" | "BL" | "BM" | "BN" | "BO" | "BQ" | "BR" | "BS" | "BT" | "BW" | "BY" | "BZ" | "CA" | "CC" | "CD" | "CF" | "CG" | "CH" | "CI" | "CK" | "CL" | "CM" | "CN" | "CO" | "CR" | "CU" | "CV" | "CW" | "CX" | "CY" | "CZ" | "DE" | "DJ" | "DK" | "DM" | "DO" | "DZ" | "EC" | "EE" | "EG" | "EH" | "ER" | "ES" | "ET" | "FI" | "FJ" | "FK" | "FM" | "FO" | "FR" | "GA" | "GB" | "GD" | "GE" | "GF" | "GG" | "GH" | "GI" | "GL" | "GM" | "GN" | "GP" | "GQ" | "GR" | "GS" | "GT" | "GU" | "GW" | "GY" | "HK" | "HN" | "HR" | "HT" | "HU" | "ID" | "IE" | "IL" | "IM" | "IN" | "IO" | "IQ" | "IR" | "IS" | "IT" | "JE" | "JM" | "JO" | "JP" | "KE" | "KG" | "KH" | "KI" | "KM" | "KN" | "KP" | "KR" | "KW" | "KY" | "KZ" | "LA" | "LB" | "LC" | "LI" | "LK" | "LR" | "LS" | "LT" | "LU" | "LV" | "LY" | "MA" | "MC" | "MD" | "ME" | "MF" | "MG" | "MH" | "MK" | "ML" | "MM" | "MN" | "MO" | "MP" | "MQ" | "MR" | "MS" | "MT" | "MU" | "MV" | "MW" | "MX" | "MY" | "MZ" | "NA" | "NC" | "NE" | "NF" | "NG" | "NI" | "NL" | "NO" | "NP" | "NR" | "NU" | "NZ" | "OM" | "PA" | "PE" | "PF" | "PG" | "PH" | "PK" | "PL" | "PM" | "PN" | "PR" | "PS" | "PT" | "PW" | "PY" | "QA" | "RE" | "RO" | "RS" | "RU" | "RW" | "SA" | "SB" | "SC" | "SD" | "SE" | "SG" | "SH" | "SI" | "SJ" | "SK" | "SL" | "SM" | "SN" | "SO" | "SR" | "SS" | "ST" | "SV" | "SX" | "SY" | "SZ" | "TC" | "TD" | "TF" | "TG" | "TH" | "TJ" | "TK" | "TL" | "TM" | "TN" | "TO" | "TR" | "TT" | "TV" | "TW" | "TZ" | "UA" | "UG" | "UM" | "US" | "UY" | "UZ" | "VA" | "VC" | "VE" | "VG" | "VI" | "VN" | "VU" | "WF" | "WS" | "XK" | "YE" | "YT" | "ZA" | "ZM" | "ZW")[]
}
```

### Firewall policy site-to-site VPN tunnel filter

```ts
{
  siteToSiteVpnTunnelId: string<uuid>
}
```

### Firewall policy source

```ts
{
  zoneId: string<uuid>
  trafficFilter?: Firewall policy source traffic filter
}
```

### Firewall policy source traffic filter

```ts
{
  type: string
}
// variants, chosen by "type":
//   "PORT" -> IntegrationFirewallPolicySourcePortFilterDto
//   "NETWORK" -> IntegrationFirewallPolicySourceNetworkFilterDto
//   "MAC_ADDRESS" -> IntegrationFirewallPolicySourceMacAddressFilterDto
//   "IP_ADDRESS" -> IntegrationFirewallPolicySourceIpAddressFilterDto
//   "IPV6_IID" -> IntegrationFirewallPolicySourceIpv6IidFilterDto
//   "REGION" -> IntegrationFirewallPolicySourceRegionFilterDto
//   "DOMAIN" -> IntegrationFirewallPolicySourceDomainFilterDto
//   "VPN_SERVER" -> IntegrationFirewallPolicySourceVpnServerFilterDto
//   "SITE_TO_SITE_VPN_TUNNEL" -> IntegrationFirewallPolicySourceSiteToSiteVpnTunnelFilterDto
```

### Firewall policy VPN server filter

```ts
{
  vpnServerIds: string<uuid>[]
  matchOpposite: boolean
}
```

### Firewall schedule

```ts
{
  mode: string
}
// variants, chosen by "mode":
//   "EVERY_DAY" -> IntegrationFirewallScheduleEveryDayDto
//   "EVERY_WEEK" -> IntegrationFirewallScheduleEveryWeekDto
//   "ONE_TIME_ONLY" -> IntegrationFirewallScheduleOneTimeOnlyDto
//   "CUSTOM" -> IntegrationFirewallScheduleCustomDto
```

### Firewall schedule time

```ts
{
  startTime: string
  stopTime: string
}
```

### Firewall zone

```ts
{
  id: string<uuid>
  name: string
  networkIds: string<uuid>[]
  metadata: User or system defined entity metadata
}
```

### Firewall zones page

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: Firewall zone[]
}
```

### Gateway Managed IPv4 Configuration

```ts
{
  autoScaleEnabled: boolean
  hostIpAddress: string
  prefixLength: integer<int32> (min=8, max=30)
  additionalHostIpSubnets?: string[]
  dhcpConfiguration?: Gateway Managed IPv4 DHCP Configuration
  natOutboundIpAddressConfiguration?: WAN NAT Outbound Configuration[]
}
```

### Gateway Managed IPv4 DHCP Configuration

```ts
{
  mode: string
}
// variants, chosen by "mode":
//   "SERVER" -> Gateway Managed IPv4 DHCP Server Configuration
//   "RELAY" -> IPv4 DHCP Relay Configuration
```

### Gateway Managed IPv4 DHCP Server Configuration

```ts
Gateway Managed IPv4 DHCP Configuration & {
  ipAddressRange?: IP address range
  gatewayIpAddressOverride?: string
  dnsServerIpAddressesOverride?: string[]
  leaseTimeSeconds?: integer<int32> (min=0, max=31536000)
  domainName?: string
  pingConflictDetectionEnabled?: boolean
  pxeConfiguration?: PXE Configuration
  ntpServerIpAddresses?: string[]
  option43Value?: string
  tftpServerAddress?: string
  timeOffsetSeconds?: integer<int32> (min=-86400, max=86400)
  wpadUrl?: string
  winsServerIpAddresses?: string[]
}
```

### Gateway managed network details

```ts
Network details & {
  isolationEnabled?: boolean
  cellularBackupEnabled?: boolean
  zoneId?: string<uuid>
  internetAccessEnabled?: boolean
  mdnsForwardingEnabled?: boolean
  ipv4Configuration?: Gateway Managed IPv4 Configuration
  ipv6Configuration?: Network IPv6 Configuration
}
```

### Gateway managed network overview

```ts
Network overview & {
  zoneId?: string<uuid>
}
```

### Guest access authorization request

```ts
Client action request & {
  timeLimitMinutes?: integer<int64> (min=1, max=1000000)
  dataUsageLimitMBytes?: integer<int64> (min=1, max=1048576)
  rxRateLimitKbps?: integer<int64> (min=2, max=100000)
  txRateLimitKbps?: integer<int64> (min=2, max=100000)
}
```

### Guest access authorization response

```ts
Client action response & {
  revokedAuthorization?: Guest authorization details
  grantedAuthorization?: Guest authorization details
}
```

### Guest access details

```ts
Local client access details & {
  authorized?: boolean
  authorization?: Guest authorization details
}
```

### Guest access overview

```ts
Local client access overview & {
  authorized?: boolean
}
```

### Guest access unauthorization request

```ts
Client action request
```

### Guest access unauthorization response

```ts
Client action response & {
  revokedAuthorization?: Guest authorization details
}
```

### Guest authorization details

```ts
{
  authorizedAt: string<date-time>
  authorizationMethod: "VOUCHER" | "API" | "OTHER"
  expiresAt: string<date-time>
  voucherId?: string<uuid>
  dataUsageLimitMBytes?: integer<int64>
  rxRateLimitKbps?: integer<int64>
  txRateLimitKbps?: integer<int64>
  usage?: Guest authorization usage details
}
```

### Guest authorization usage details

```ts
{
  durationSec: integer<int64>
  rxBytes: integer<int64>
  txBytes: integer<int64>
  bytes: integer<int64>
}
```

### Hotspot guest

```ts
{
  id: string<uuid>
  macAddress: string
  authorization: Guest authorization details
  guestDetails?: Hotspot guest details
  personalWifiPassword?: Hotspot guest personal WiFi password
}
```

### Hotspot guest details

```ts
{
  roomNumber?: string
  firstName?: string
  lastName?: string
  email?: string
}
```

### Hotspot guest page

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: Hotspot guest[]
}
```

### Hotspot guest personal WiFi password

```ts
{
  ssid: string
  chosenByGuest: boolean
  password?: string
}
```

### Hotspot guest unauthorization result

```ts
{
  unauthorizedGuestDeviceCount: integer<int64>
}
```

### Hotspot voucher creation request

```ts
{
  count?: integer<int32> (min=1, max=1000, default=1)
  name: string (minLen=1)
  authorizedGuestLimit?: integer<int64> (min=1)
  timeLimitMinutes: integer<int64> (min=1, max=1000000)
  dataUsageLimitMBytes?: integer<int64> (min=1, max=1048576)
  rxRateLimitKbps?: integer<int64> (min=2, max=100000)
  txRateLimitKbps?: integer<int64> (min=2, max=100000)
}
```

### Hotspot voucher detail page

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: Hotspot voucher details[]
}
```

### Hotspot voucher details

```ts
{
  id: string<uuid>
  createdAt: string<date-time>
  name: string
  code: string
  authorizedGuestLimit?: integer<int64>
  authorizedGuestCount: integer<int64>
  activatedAt?: string<date-time>
  expiresAt?: string<date-time>
  expired: boolean
  timeLimitMinutes: integer<int64>
  dataUsageLimitMBytes?: integer<int64>
  rxRateLimitKbps?: integer<int64>
  txRateLimitKbps?: integer<int64>
}
```

### Integration blackout schedule configuration

```ts
{
  days: Blackout schedule configuration per day[]
}
```

### IntegrationAclRuleDevicesFilterDto

```ts
ACL rule device filter & {
  deviceIds?: string<uuid>[]
}
```

### IntegrationAclRulePageDto

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: ACL ruleObject[]
}
```

### IntegrationDerivedSiteToSiteTunnelMetadata

```ts
Site-to-site VPN tunnel metadata & {
  source?: "SDWAN"
}
```

### IntegrationDeviceAdoptionRequestDto

```ts
{
  macAddress: string
  ignoreDeviceLimit: boolean
}
```

### IntegrationDeviceTagPageDto

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: Device tag[]
}
```

### IntegrationDnsAaaaRecordCreateUpdateDto

```ts
Create or update DNS policy & {
  domain?: string (minLen=1, maxLen=127)
  ipv6Address?: string
  ttlSeconds?: integer<int32> (min=0, max=86400)
}
```

### IntegrationDnsAaaaRecordDto

```ts
DNS policy & {
  domain?: string (minLen=1, maxLen=127)
  ipv6Address?: string
  ttlSeconds?: integer<int32> (min=0, max=86400)
}
```

### IntegrationDnsARecordCreateUpdateDto

```ts
Create or update DNS policy & {
  domain?: string (minLen=1, maxLen=127)
  ipv4Address?: string
  ttlSeconds?: integer<int32> (min=0, max=86400)
}
```

### IntegrationDnsARecordDto

```ts
DNS policy & {
  domain?: string (minLen=1, maxLen=127)
  ipv4Address?: string
  ttlSeconds?: integer<int32> (min=0, max=86400)
}
```

### IntegrationDnsCnameRecordCreateUpdateDto

```ts
Create or update DNS policy & {
  domain?: string (minLen=1, maxLen=127)
  targetDomain?: string (minLen=1, maxLen=127)
  ttlSeconds?: integer<int32> (min=0, max=604800)
}
```

### IntegrationDnsCnameRecordDto

```ts
DNS policy & {
  domain?: string (minLen=1, maxLen=127)
  targetDomain?: string (minLen=1, maxLen=127)
  ttlSeconds?: integer<int32> (min=0, max=604800)
}
```

### IntegrationDnsForwardDomainPolicyCreateUpdateDto

```ts
Create or update DNS policy & {
  domain?: string (minLen=1, maxLen=127)
  ipAddress?: string
}
```

### IntegrationDnsForwardDomainPolicyDto

```ts
DNS policy & {
  domain?: string (minLen=1, maxLen=127)
  ipAddress?: string
}
```

### IntegrationDnsMxRecordCreateUpdateDto

```ts
Create or update DNS policy & {
  domain?: string (minLen=1, maxLen=127)
  mailServerDomain?: string (minLen=1, maxLen=127)
  priority?: integer<int32> (min=0, max=65535)
}
```

### IntegrationDnsMxRecordDto

```ts
DNS policy & {
  domain?: string (minLen=1, maxLen=127)
  mailServerDomain?: string (minLen=1, maxLen=127)
  priority?: integer<int32> (min=0, max=65535)
}
```

### IntegrationDnsPolicyPageDto

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: DNS policy[]
}
```

### IntegrationDnsSrvRecordCreateUpdateDto

```ts
Create or update DNS policy & {
  domain?: string (minLen=1, maxLen=127)
  serverDomain?: string (minLen=1, maxLen=127)
  service?: string
  protocol?: string
  port?: integer<int32> (min=0, max=65535)
  priority?: integer<int32> (min=0, max=65535)
  weight?: integer<int32> (min=0, max=65535)
}
```

### IntegrationDnsSrvRecordDto

```ts
DNS policy & {
  domain?: string (minLen=1, maxLen=127)
  serverDomain?: string (minLen=1, maxLen=127)
  service?: string
  protocol?: string
  port?: integer<int32> (min=0, max=65535)
  priority?: integer<int32> (min=0, max=65535)
  weight?: integer<int32> (min=0, max=65535)
}
```

### IntegrationDnsTxtRecordCreateUpdateDto

```ts
Create or update DNS policy & {
  domain?: string (minLen=1, maxLen=127)
  text?: string (minLen=1, maxLen=1024)
}
```

### IntegrationDnsTxtRecordDto

```ts
DNS policy & {
  domain?: string (minLen=1, maxLen=127)
  text?: string (minLen=1, maxLen=1024)
}
```

### IntegrationFirewallPolicyActionAllowDto

```ts
Firewall policy action & {
  allowReturnTraffic?: boolean
}
```

### IntegrationFirewallPolicyActionBlockDto

```ts
Firewall policy action
```

### IntegrationFirewallPolicyActionRejectDto

```ts
Firewall policy action
```

### IntegrationFirewallPolicyDestinationApplicationCategoryFilterDto

```ts
Firewall policy destination traffic filter & {
  applicationCategoryFilter?: Firewall policy application category filter
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicyDestinationApplicationFilterDto

```ts
Firewall policy destination traffic filter & {
  applicationFilter?: Firewall policy application filter
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicyDestinationDomainFilterDto

```ts
Firewall policy destination traffic filter & {
  domainFilter?: Firewall policy domain filter
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicyDestinationIpAddressFilterDto

```ts
Firewall policy destination traffic filter & {
  ipAddressFilter?: Firewall policy IP address filter
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicyDestinationIpv6IidFilterDto

```ts
Firewall policy destination traffic filter & {
  ipv6IidFilter?: Firewall policy IPv6 interface identifier filter
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicyDestinationNetworkFilterDto

```ts
Firewall policy destination traffic filter & {
  networkFilter?: Firewall policy network filter
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicyDestinationPortFilterDto

```ts
Firewall policy destination traffic filter & {
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicyDestinationRegionFilterDto

```ts
Firewall policy destination traffic filter & {
  regionFilter?: Firewall policy region filter
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicyDestinationSiteToSiteVpnTunnelFilterDto

```ts
Firewall policy destination traffic filter & {
  siteToSiteVpnTunnelFilter?: Firewall policy site-to-site VPN tunnel filter
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicyDestinationVpnServerFilterDto

```ts
Firewall policy destination traffic filter & {
  vpnServerFilter?: Firewall policy VPN server filter
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicyIpAddressTrafficMatchingListFilterDto

```ts
Firewall policy IP address filter & {
  trafficMatchingListId?: string<uuid>
}
```

### IntegrationFirewallPolicyIpMatchingIpAddressDto

```ts
IP matching & {
  value?: string
}
```

### IntegrationFirewallPolicyIpMatchingRangeDto

```ts
IP matching & {
  start?: string
  stop?: string
}
```

### IntegrationFirewallPolicyIpMatchingSubnetDto

```ts
IP matching & {
  value?: string
}
```

### IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolDefaultDto

```ts
Firewall policy IPv4 and IPv6 named protocol
```

### IntegrationFirewallPolicyIpv4AndIpv6NamedProtocolFilterDto

```ts
Firewall policy IPv4 and IPv6 protocol & {
  protocol?: Firewall policy IPv4 and IPv6 named protocol
  matchOpposite?: boolean
}
```

### IntegrationFirewallPolicyIpv4AndIpv6ProtocolPresetFilterDto

```ts
Firewall policy IPv4 and IPv6 protocol & {
  preset?: Firewall policy IPv4 and IPv6 protocol preset
}
```

### IntegrationFirewallPolicyIpv4AndIpv6ProtocolPresetTcpUdpDto

```ts
Firewall policy IPv4 and IPv6 protocol preset
```

### IntegrationFirewallPolicyIpv4AndIpv6ProtocolScopeDto

```ts
Firewall policy IP protocol scope & {
  protocolFilter?: Firewall policy IPv4 and IPv6 protocol
}
```

### IntegrationFirewallPolicyIpv4NamedProtocolDefaultDto

```ts
Firewall policy IPv4 named protocol
```

### IntegrationFirewallPolicyIpv4NamedProtocolFilterDto

```ts
Firewall policy IPv4 protocol & {
  protocol?: Firewall policy IPv4 named protocol
  matchOpposite?: boolean
}
```

### IntegrationFirewallPolicyIpv4NamedProtocolIcmpDto

```ts
Firewall policy IPv4 named protocol & {
  typenameFilter?: "ADDRESS_MASK_REPLY" | "ADDRESS_MASK_REQUEST" | "COMMUNICATION_PROHIBITED" | "DESTINATION_UNREACHABLE" | "ECHO_REPLY" | "ECHO_REQUEST" | "FRAGMENTATION_NEEDED" | "HOST_PRECEDENCE_VIOLATION" | "HOST_PROHIBITED" | "HOST_REDIRECT" | "HOST_UNKNOWN" | "HOST_UNREACHABLE" | "IP_HEADER_BAD" | "NETWORK_PROHIBITED" | "NETWORK_REDIRECT" | "NETWORK_UNKNOWN" | "NETWORK_UNREACHABLE" | "PARAMETER_PROBLEM" | "PORT_UNREACHABLE" | "PRECEDENCE_CUTOFF" | "PROTOCOL_UNREACHABLE" | "REDIRECT" | "REQUIRED_OPTION_MISSING" | "ROUTER_ADVERTISEMENT" | "ROUTER_SOLICITATION" | "SOURCE_QUENCH" | "SOURCE_ROUTE_FAILED" | "TIME_EXCEEDED" | "TIMESTAMP_REPLY" | "TIMESTAMP_REQUEST" | "TOS_HOST_REDIRECT" | "TOS_HOST_UNREACHABLE" | "TOS_NETWORK_REDIRECT" | "TOS_NETWORK_UNREACHABLE" | "TTL_ZERO_DURING_REASSEMBLY" | "TTL_ZERO_DURING_TRANSIT"
}
```

### IntegrationFirewallPolicyIpv4ProtocolPresetFilterDto

```ts
Firewall policy IPv4 protocol & {
  preset?: Firewall policy IPv4 protocol preset
}
```

### IntegrationFirewallPolicyIpv4ProtocolPresetTcpUdpDto

```ts
Firewall policy IPv4 protocol preset
```

### IntegrationFirewallPolicyIpv4ProtocolScopeDto

```ts
Firewall policy IP protocol scope & {
  protocolFilter?: Firewall policy IPv4 protocol
}
```

### IntegrationFirewallPolicyIpv6NamedProtocolDefaultDto

```ts
Firewall policy IPv6 named protocol
```

### IntegrationFirewallPolicyIpv6NamedProtocolFilterDto

```ts
Firewall policy IPv6 protocol & {
  protocol?: Firewall policy IPv6 named protocol
  matchOpposite?: boolean
}
```

### IntegrationFirewallPolicyIpv6NamedProtocolIcmpv6Dto

```ts
Firewall policy IPv6 named protocol & {
  typenameFilter?: "ADDRESS_UNREACHABLE" | "BAD_HEADER" | "BEYOND_SCOPE" | "COMMUNICATION_PROHIBITED" | "DESTINATION_UNREACHABLE" | "ECHO_REPLY" | "ECHO_REQUEST" | "FAILED_POLICY" | "NEIGHBOR_ADVERTISEMENT" | "NEIGHBOR_SOLICITATION" | "NO_ROUTE" | "PACKET_TOO_BIG" | "PARAMETER_PROBLEM" | "PORT_UNREACHABLE" | "REDIRECT" | "REJECT_ROUTE" | "ROUTER_ADVERTISEMENT" | "ROUTER_SOLICITATION" | "TIME_EXCEEDED" | "TTL_ZERO_DURING_REASSEMBLY" | "TTL_ZERO_DURING_TRANSIT" | "UNKNOWN_HEADER_TYPE" | "UNKNOWN_OPTION"
}
```

### IntegrationFirewallPolicyIpv6ProtocolPresetFilterDto

```ts
Firewall policy IPv6 protocol & {
  preset?: Firewall policy IPv6 protocol preset
}
```

### IntegrationFirewallPolicyIpv6ProtocolPresetTcpUdpDto

```ts
Firewall policy IPv6 protocol preset
```

### IntegrationFirewallPolicyIpv6ProtocolScopeDto

```ts
Firewall policy IP protocol scope & {
  protocolFilter?: Firewall policy IPv6 protocol
}
```

### IntegrationFirewallPolicyOrderingDto

```ts
{
  orderedFirewallPolicyIds: Ordered firewall policy IDs
}
```

### IntegrationFirewallPolicyPortReferenceFilterDto

```ts
Firewall policy port filter & {
  trafficMatchingListId?: string<uuid>
}
```

### IntegrationFirewallPolicyPortValueFilterDto

```ts
Firewall policy port filter & {
  items?: Port matching[]
}
```

### IntegrationFirewallPolicySourceDomainFilterDto

```ts
Firewall policy source traffic filter & {
  domainFilter?: Firewall policy domain filter
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicySourceIpAddressFilterDto

```ts
Firewall policy source traffic filter & {
  ipAddressFilter?: Firewall policy IP address filter
  macAddressFilter?: string
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicySourceIpv6IidFilterDto

```ts
Firewall policy source traffic filter & {
  ipv6IidFilter?: Firewall policy IPv6 interface identifier filter
  macAddressFilter?: string
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicySourceMacAddressFilterDto

```ts
Firewall policy source traffic filter & {
  macAddressFilter?: Firewall policy MAC address filter
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicySourceNetworkFilterDto

```ts
Firewall policy source traffic filter & {
  networkFilter?: Firewall policy network filter
  macAddressFilter?: string
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicySourcePortFilterDto

```ts
Firewall policy source traffic filter & {
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicySourceRegionFilterDto

```ts
Firewall policy source traffic filter & {
  regionFilter?: Firewall policy region filter
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicySourceSiteToSiteVpnTunnelFilterDto

```ts
Firewall policy source traffic filter & {
  siteToSiteVpnTunnelFilter?: Firewall policy site-to-site VPN tunnel filter
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicySourceVpnServerFilterDto

```ts
Firewall policy source traffic filter & {
  vpnServerFilter?: Firewall policy VPN server filter
  portFilter?: Firewall policy port filter
}
```

### IntegrationFirewallPolicySpecificDomainFilterDto

```ts
Firewall policy domain filter & {
  domains?: string[]
}
```

### IntegrationFirewallPolicySpecificIpAddressFilterDto

```ts
Firewall policy IP address filter & {
  items?: IP matching[]
}
```

### IntegrationFirewallScheduleCustomDto

```ts
Firewall schedule & {
  timeFilter?: Firewall schedule time
  repeatOnDays?: ("MONDAY" | "TUESDAY" | "WEDNESDAY" | "THURSDAY" | "FRIDAY" | "SATURDAY" | "SUNDAY")[]
  startDate?: string<date>
  stopDate?: string<date>
}
```

### IntegrationFirewallScheduleEveryDayDto

```ts
Firewall schedule & {
  timeFilter?: Firewall schedule time
}
```

### IntegrationFirewallScheduleEveryWeekDto

```ts
Firewall schedule & {
  timeFilter?: Firewall schedule time
  repeatOnDays?: ("MONDAY" | "TUESDAY" | "WEDNESDAY" | "THURSDAY" | "FRIDAY" | "SATURDAY" | "SUNDAY")[]
}
```

### IntegrationFirewallScheduleOneTimeOnlyDto

```ts
Firewall schedule & {
  timeFilter?: Firewall schedule time
  date?: string<date>
}
```

### IntegrationGatewayManagedNetworkCreateUpdateDto

```ts
Create or update Network & {
  isolationEnabled?: boolean
  cellularBackupEnabled?: boolean
  zoneId?: string<uuid>
  internetAccessEnabled?: boolean
  mdnsForwardingEnabled?: boolean
  ipv4Configuration?: Gateway Managed IPv4 Configuration
  ipv6Configuration?: Network IPv6 Configuration
}
```

### IntegrationIotOptimizedWifiBroadcastCreateUpdateDto

```ts
Wifi broadcast create or update
```

### IntegrationIotOptimizedWifiBroadcastDetailDto

```ts
Wifi broadcast details
```

### IntegrationIotOptimizedWifiBroadcastOverviewDto

```ts
Wifi broadcast overview
```

### IntegrationIpAclRuleCreateUpdateDto

```ts
ACL rule update & {
  sourceFilter?: IP ACL rule endpoint
  destinationFilter?: IP ACL rule endpoint
  protocolFilter?: ("TCP" | "UDP")[]
}
```

### IntegrationIpAclRuleDto

```ts
ACL rule & {
  sourceFilter?: IP ACL rule endpoint
  destinationFilter?: IP ACL rule endpoint
  protocolFilter?: ("TCP" | "UDP")[]
} & ACL ruleObject
```

### IntegrationIpAclRuleNetworkEndpointFilterDto

```ts
IP ACL rule endpoint & {
  networkIds?: string<uuid>[]
  portFilter?: integer<int32> (min=1, max=65535)[]
}
```

### IntegrationIpAclRulePortEndpointFilterDto

```ts
IP ACL rule endpoint & {
  portFilter?: integer<int32> (min=1, max=65535)[]
}
```

### IntegrationIpAclRuleSubnetEndpointFilterDto

```ts
IP ACL rule endpoint & {
  ipAddressesOrSubnets?: string (minLen=1)[]
  portFilter?: integer<int32> (min=1, max=65535)[]
}
```

### IntegrationIpV4TrafficMatchingListCreateUpdateDto

```ts
Create or update traffic matching list & {
  items?: IPv4 matching[]
}
```

### IntegrationIpV4TrafficMatchingListDto

```ts
Traffic matching list & {
  items?: IPv4 matching[]
}
```

### IntegrationIpv6AddressSuffixRangeSelectorDto

```ts
{
  start: string
  stop: string
}
```

### IntegrationIpV6TrafficMatchingListCreateUpdateDto

```ts
Create or update traffic matching list & {
  items?: IPv6 matching[]
}
```

### IntegrationIpV6TrafficMatchingListDto

```ts
Traffic matching list & {
  items?: IPv6 matching[]
}
```

### IntegrationL2tpServerOverviewDto

```ts
VPN server overview
```

### IntegrationLagMemberDto

```ts
{
  deviceId: string<uuid>
  portIdxs: integer<int32>[]
}
```

### IntegrationLagPageDto

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: LAG details[]
}
```

### IntegrationLocalLagGlobalDto

```ts
LAG details & {
  members?: IntegrationLagMemberDto[]
}
```

### IntegrationLocalLagLocalDto

```ts
{
  id: string<uuid>
  portIdxs: integer<int32>[]
  metadata: User defined entity metadata
}
```

### IntegrationMacAclRuleCreateUpdateDto

```ts
ACL rule update & {
  sourceFilter?: MAC ACL rule endpoint
  destinationFilter?: MAC ACL rule endpoint
  networkIdFilter?: string<uuid>
}
```

### IntegrationMacAclRuleDto

```ts
ACL rule & {
  sourceFilter?: MAC ACL rule endpoint
  destinationFilter?: MAC ACL rule endpoint
  networkIdFilter?: string<uuid>
} & ACL ruleObject
```

### IntegrationMacAclRuleMacAddressEndpointFilterDto

```ts
MAC ACL rule endpoint & {
  macAddresses?: string[]
  prefixLength?: integer<int32> (min=1, max=48)
}
```

### IntegrationMcLagDomainDto

```ts
{
  id: string<uuid>
  name: string
  peers: IntegrationMcLagPeerDto[]
  lags: IntegrationMcLagLocalDto[]
  metadata: User defined entity metadata
}
```

### IntegrationMcLagDomainDtoPageDto

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: IntegrationMcLagDomainDto[]
}
```

### IntegrationMcLagGlobalDto

```ts
LAG details & {
  mcLagDomainId?: string<uuid>
  members?: IntegrationLagMemberDto[]
}
```

### IntegrationMcLagLocalDto

```ts
{
  id: string<uuid>
  members: IntegrationLagMemberDto[]
  metadata: User defined entity metadata
}
```

### IntegrationMcLagPeerDto

```ts
{
  role: "TOP" | "BOTTOM"
  deviceId: string<uuid>
  linkPortIdxs: integer<int32>[]
}
```

### IntegrationOpenVpnServerOverviewDto

```ts
VPN server overview
```

### IntegrationPortTrafficMatchingListCreateUpdateDto

```ts
Create or update traffic matching list & {
  items?: Port matching[]
}
```

### IntegrationPortTrafficMatchingListDto

```ts
Traffic matching list & {
  items?: Port matching[]
}
```

### IntegrationPptpServerOverviewDto

```ts
VPN server overview
```

### IntegrationSiteToSiteIpsecTunnelOverviewDto

```ts
Site-to-site VPN tunnel overview
```

### IntegrationSiteToSiteOpenVpnTunnelOverviewDto

```ts
Site-to-site VPN tunnel overview
```

### IntegrationSiteToSiteVpnTunnelOverviewPageDto

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: Site-to-site VPN tunnel overview[]
}
```

### IntegrationSiteToSiteWireguardTunnelOverviewDto

```ts
Site-to-site VPN tunnel overview
```

### IntegrationStandardWifiBroadcastCreateUpdateDto

```ts
Wifi broadcast create or update & {
  broadcastingFrequenciesGHz?: (2.4 | 5 | 6)[]
  hotspotConfiguration?: Wifi hotspot configuration
  mloEnabled?: boolean
  bandSteeringEnabled?: boolean
  arpProxyEnabled?: boolean
  bssTransitionEnabled?: boolean
  advertiseDeviceName?: boolean
  dtimPeriodByFrequencyGHzOverride?: IntegrationWifiDtimPeriodConfigurationDto
  dnsAssistanceConfiguration?: DNS assistance configuration
  handoffSuggestionsConfiguration?: IntegrationWifiHandoffSuggestionsConfigurationDto
}
```

### IntegrationStandardWifiBroadcastDetailDto

```ts
Wifi broadcast details & {
  broadcastingFrequenciesGHz?: (2.4 | 5 | 6)[]
  hotspotConfiguration?: Wifi hotspot configuration
  mloEnabled?: boolean
  bandSteeringEnabled?: boolean
  arpProxyEnabled?: boolean
  bssTransitionEnabled?: boolean
  advertiseDeviceName?: boolean
  dtimPeriodByFrequencyGHzOverride?: IntegrationWifiDtimPeriodConfigurationDto
  dnsAssistanceConfiguration?: DNS assistance configuration
  handoffSuggestionsConfiguration?: IntegrationWifiHandoffSuggestionsConfigurationDto
}
```

### IntegrationStandardWifiBroadcastOverviewDto

```ts
Wifi broadcast overview & {
  broadcastingFrequenciesGHz?: (2.4 | 5 | 6)[]
  hotspotConfiguration?: IntegrationWifiHotspotConfigurationOverviewDto
}
```

### IntegrationSwitchManagedNetworkCreateUpdateDto

```ts
Create or update Network & {
  isolationEnabled?: boolean
  cellularBackupEnabled?: boolean
  deviceId?: string<uuid>
  ipv4Configuration?: Switch Managed IPv4 Configuration
}
```

### IntegrationSwitchStackDto

```ts
{
  id: string<uuid>
  deviceId?: string<uuid>
  name: string
  units: IntegrationSwitchStackUnitDto[]
  lags: IntegrationSwitchStackLagLocalDto[]
  metadata: User defined entity metadata
}
```

### IntegrationSwitchStackDtoPageDto

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: IntegrationSwitchStackDto[]
}
```

### IntegrationSwitchStackLagGlobalDto

```ts
LAG details & {
  switchStackId?: string<uuid>
  members?: IntegrationSwitchStackLagMemberDto[]
}
```

### IntegrationSwitchStackLagLocalDto

```ts
{
  id: string<uuid>
  members: IntegrationSwitchStackLagMemberDto[]
  metadata: User defined entity metadata
}
```

### IntegrationSwitchStackLagMemberDto

```ts
{
  unitMacAddress: string
  unitId: integer<int32>
  portIdxs: integer<int32>[]
}
```

### IntegrationSwitchStackUnitDto

```ts
{
  id: integer<int32>
  macAddress: string
  role?: "ACTIVE_CONTROLLER" | "BACKUP_CONTROLLER" | "MEMBER"
  order?: integer<int32>
}
```

### IntegrationUidVpnServerOverviewDto

```ts
VPN server overview
```

### IntegrationUnmanagedNetworkCreateUpdateDto

```ts
Create or update Network
```

### IntegrationVoucherCreationResultDto

```ts
{
  vouchers?: Hotspot voucher details[]
}
```

### IntegrationVpnServerOverviewPageDto

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: VPN server overview[]
}
```

### IntegrationWifiBasicDataRateConfigurationDto

```ts
{
  2.4: "1000" | "2000" | "5500" | "6000" | "9000" | "11000" | "12000" | "24000"
  5: "6000" | "9000" | "12000" | "24000"
}
```

### IntegrationWifiBlackoutScheduleConfigurationPerAllDayDto

```ts
Blackout schedule configuration per day
```

### IntegrationWifiBlackoutScheduleConfigurationPerDayWithTimeRangeDto

```ts
Blackout schedule configuration per day & {
  timeRanges?: IntegrationWifiBlackoutScheduleConfigurationTimeRangeDto[]
}
```

### IntegrationWifiBlackoutScheduleConfigurationTimeRangeDto

```ts
{
  startTime: string
  endTime: string
}
```

### IntegrationWifiBroadcastPageDto

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: Wifi broadcast overview[]
}
```

### IntegrationWifiCaptivePortalConfigurationDetailDto

```ts
Wifi hotspot configuration
```

### IntegrationWifiClientFilteringPolicyDto

```ts
{
  action: "ALLOW" | "BLOCK"
  macAddressFilter: string[]
}
```

### IntegrationWifiDerivedNasIdDto

```ts
Wifi Radius NAS ID configuration & {
  source?: "DEVICE_MAC_ADDRESS" | "DEVICE_NAME" | "SITE_NAME" | "BSSID"
}
```

### IntegrationWifiDevicesFilterDto

```ts
Broadcasting device filter & {
  deviceIds?: string<uuid>[]
}
```

### IntegrationWifiDeviceTagsFilterDto

```ts
Broadcasting device filter & {
  deviceTagIds?: string<uuid>[]
}
```

### IntegrationWifiDnsAssistanceAutoConfigurationDto

```ts
DNS assistance configuration
```

### IntegrationWifiDnsAssistanceManualConfigurationDto

```ts
DNS assistance configuration & {
  servers?: string[]
}
```

### IntegrationWifiDtimPeriodConfigurationDto

```ts
{
  2.4: integer<int32> (min=1, max=255)
  5: integer<int32> (min=1, max=255)
  6: integer<int32> (min=1, max=255)
}
```

### IntegrationWifiEnterpriseRadiusConfigurationDto

```ts
{
  profileId: string<uuid>
  nasId: Wifi Radius NAS ID configuration
  macAuthenticationConfiguration?: IntegrationWifiRadiusMacAuthenticationConfigurationDto
}
```

### IntegrationWifiHandoffSuggestionsConfigurationDto

```ts
{
  band5GHzRssiThreshold?: integer<int32> (min=-80, max=-60)
  band6GHzRssiThreshold?: integer<int32> (min=-90, max=-70)
}
```

### IntegrationWifiHotspotConfigurationOverviewDto

```ts
{
  type: "CAPTIVE_PORTAL" | "PASSPOINT"
}
```

### IntegrationWifiMdnsProxyAllowPolicyDto

```ts
mDNS proxy policy & {
  serviceFilter?: mDNS service[]
  bridgingNetworkIds?: string<uuid>[]
}
```

### IntegrationWifiMdnsProxyAutoConfigurationDto

```ts
mDNS filtering configuration
```

### IntegrationWifiMdnsProxyBlockPolicyDto

```ts
mDNS proxy policy
```

### IntegrationWifiMdnsProxyCustomConfigurationDto

```ts
mDNS filtering configuration & {
  policies?: mDNS proxy policy[]
}
```

### IntegrationWifiMdnsProxyCustomServiceDto

```ts
mDNS service & {
  name?: string (minLen=1)
  typeDomain?: string (minLen=1)
}
```

### IntegrationWifiMdnsProxyPredefinedServiceDto

```ts
mDNS service & {
  name?: "AMAZON_DEVICES" | "ANDROID_TV_REMOTE" | "APPLE_AIR_DROP" | "APPLE_AIR_PLAY" | "APPLE_FILE_SHARING" | "APPLE_ICHAT" | "APPLE_ITUNES" | "AQARA" | "BOSE" | "DNS_SERVICE_DISCOVERY" | "FTP_SERVERS" | "GOOGLE_CHROMECAST" | "HOMEKIT" | "MATTER_NETWORK" | "PHILIPS_HUE" | "PRINTERS" | "ROKU" | "SCANNERS" | "SHELLY" | "SONOS" | "SPOTIFY_CONNECT" | "SSH_SERVERS" | "TIME_CAPSULE" | "WEB_SERVERS" | "WINDOWS_FILE_SHARING_SAMBA"
}
```

### IntegrationWifiMulticastFilteringAllowPolicyDto

```ts
Multicast filtering policy & {
  sourceMacAddressFilter?: string[]
}
```

### IntegrationWifiMulticastFilteringBlockPolicyDto

```ts
Multicast filtering policy
```

### IntegrationWifiNativeNetworkDto

```ts
Wifi network reference
```

### IntegrationWifiNonEnterpriseRadiusConfigurationDto

```ts
{
  profileId: string<uuid>
  nasId: Wifi Radius NAS ID configuration
  macAuthenticationConfiguration: IntegrationWifiRadiusMacAuthenticationConfigurationDto
}
```

### IntegrationWifiOpenSecurityConfigurationDetailDto

```ts
Wifi security configuration detailObject & {
  radiusConfiguration?: IntegrationWifiNonEnterpriseRadiusConfigurationDto
  encryption?: "ENHANCED_OPEN" | "ENHANCED_OPEN_WITH_TRANSITION"
}
```

### IntegrationWifiOpenSecurityConfigurationOverviewDto

```ts
Wifi security configuration overview
```

### IntegrationWifiPasspointConfigurationDetailDto

```ts
Wifi hotspot configuration
```

### IntegrationWifiPresharedKeyDto

```ts
{
  network: Wifi network reference
  passphrase: string
}
```

### IntegrationWifiRadiusMacAuthenticationConfigurationDto

```ts
{
  macAddressFormat: "UPPERCASE_NOT_SEPARATED" | "UPPERCASE_DASH_SEPARATED" | "UPPERCASE_COLON_SEPARATED" | "LOWERCASE_NOT_SEPARATED" | "LOWERCASE_COLON_SEPARATED" | "LOWERCASE_DASH_SEPARATED"
}
```

### IntegrationWifiSaeConfigurationDto

```ts
{
  anticloggingThresholdSeconds: integer<int32> (min=1, max=60)
  syncTimeSeconds: integer<int32> (min=1, max=60)
}
```

### IntegrationWifiSpecificNetworkDto

```ts
Wifi network reference & {
  networkId?: string<uuid>
}
```

### IntegrationWifiUserDefinedNasIdDto

```ts
Wifi Radius NAS ID configuration & {
  value?: string
}
```

### IntegrationWifiWpa2EnterpriseSecurityConfigurationDetailDto

```ts
Wifi security configuration detailObject & {
  groupRekeyIntervalSeconds?: integer<int32> (min=1, max=86400)
  fastRoamingEnabled?: boolean
  radiusConfiguration?: IntegrationWifiEnterpriseRadiusConfigurationDto
  coaEnabled?: boolean
  pmfMode?: "REQUIRED" | "OPTIONAL"
}
```

### IntegrationWifiWpa2EnterpriseSecurityConfigurationOverviewDto

```ts
Wifi security configuration overview
```

### IntegrationWifiWpa2PersonalSecurityConfigurationDetailDto

```ts
Wifi security configuration detailObject & {
  groupRekeyIntervalSeconds?: integer<int32> (min=1, max=86400)
  fastRoamingEnabled?: boolean
  radiusConfiguration?: IntegrationWifiNonEnterpriseRadiusConfigurationDto
  passphrase?: string (minLen=8, maxLen=63)
  presharedKeys?: IntegrationWifiPresharedKeyDto[]
  pmfMode?: "REQUIRED" | "OPTIONAL"
}
```

### IntegrationWifiWpa2PersonalSecurityConfigurationOverviewDto

```ts
Wifi security configuration overview & {
  presharedKeyNetworkIds?: Wifi network reference[]
}
```

### IntegrationWifiWpa2Wpa3EnterpriseSecurityConfigurationDetailDto

```ts
Wifi security configuration detailObject & {
  groupRekeyIntervalSeconds?: integer<int32> (min=1, max=86400)
  fastRoamingEnabled?: boolean
  radiusConfiguration?: IntegrationWifiEnterpriseRadiusConfigurationDto
  coaEnabled?: boolean
  pmfMode?: "REQUIRED" | "OPTIONAL"
  wpa3FastRoamingEnabled?: boolean
}
```

### IntegrationWifiWpa2Wpa3EnterpriseSecurityConfigurationOverviewDto

```ts
Wifi security configuration overview
```

### IntegrationWifiWpa2Wpa3PersonalSecurityConfigurationDetailDto

```ts
Wifi security configuration detailObject & {
  groupRekeyIntervalSeconds?: integer<int32> (min=1, max=86400)
  fastRoamingEnabled?: boolean
  radiusConfiguration?: IntegrationWifiNonEnterpriseRadiusConfigurationDto
  passphrase?: string (minLen=8, maxLen=63)
  pmfMode?: "REQUIRED" | "OPTIONAL"
  saeConfiguration?: IntegrationWifiSaeConfigurationDto
  wpa3FastRoamingEnabled?: boolean
}
```

### IntegrationWifiWpa2Wpa3PersonalSecurityConfigurationOverviewDto

```ts
Wifi security configuration overview
```

### IntegrationWifiWpa3EnterpriseSecurityConfigurationDetailDto

```ts
Wifi security configuration detailObject & {
  groupRekeyIntervalSeconds?: integer<int32> (min=1, max=86400)
  fastRoamingEnabled?: boolean
  radiusConfiguration?: IntegrationWifiEnterpriseRadiusConfigurationDto
  coaEnabled?: boolean
  securityMode?: "DEFAULT" | "HIGH_SECURITY_192_BIT"
}
```

### IntegrationWifiWpa3EnterpriseSecurityConfigurationOverviewDto

```ts
Wifi security configuration overview
```

### IntegrationWifiWpa3PersonalSecurityConfigurationDetailDto

```ts
Wifi security configuration detailObject & {
  groupRekeyIntervalSeconds?: integer<int32> (min=1, max=86400)
  fastRoamingEnabled?: boolean
  radiusConfiguration?: IntegrationWifiNonEnterpriseRadiusConfigurationDto
  passphrase?: string (minLen=8, maxLen=63)
  saeConfiguration?: IntegrationWifiSaeConfigurationDto
}
```

### IntegrationWifiWpa3PersonalSecurityConfigurationOverviewDto

```ts
Wifi security configuration overview
```

### IntegrationWireguardServerOverviewDto

```ts
VPN server overview
```

### IP ACL rule endpoint

```ts
{
  type: string
}
// variants, chosen by "type":
//   "IP_ADDRESSES_OR_SUBNETS" -> IntegrationIpAclRuleSubnetEndpointFilterDto
//   "NETWORKS" -> IntegrationIpAclRuleNetworkEndpointFilterDto
//   "PORTS" -> IntegrationIpAclRulePortEndpointFilterDto
```

### IP address range

```ts
{
  start: string
  stop: string
}
```

### IP address range selector

```ts
IP address selector & {
  start?: string
  stop?: string
}
```

### IP address selector

```ts
{
  type: string
}
// variants, chosen by "type":
//   "IP_ADDRESS" -> IP Address selector
//   "IP_ADDRESS_RANGE" -> IP address range selector
```

### IP Address selector

```ts
IP address selector & {
  value?: string
}
```

### IP matching

```ts
{
  type: string
}
// variants, chosen by "type":
//   "IP_ADDRESS" -> IntegrationFirewallPolicyIpMatchingIpAddressDto
//   "SUBNET" -> IntegrationFirewallPolicyIpMatchingSubnetDto
//   "IP_ADDRESS_RANGE" -> IntegrationFirewallPolicyIpMatchingRangeDto
```

### IPv4 DHCP Relay Configuration

```ts
Gateway Managed IPv4 DHCP Configuration & {
  dhcpServerIpAddresses?: string[]
} & Switch Managed IPv4 DHCP Configuration
```

### IPv4 DHCP Server Configuration

```ts
Switch Managed IPv4 DHCP Configuration & {
  ipAddressRange?: IP address range
  gatewayIpAddressOverride?: string
  dnsServerIpAddressesOverride?: string[]
  leaseTimeSeconds?: integer<int32> (min=0, max=31536000)
  domainName?: string
}
```

### IPv4 matching

```ts
{
  type: string
}
// variants, chosen by "type":
//   "IP_ADDRESS" -> Address IPv4 matching
//   "SUBNET" -> Subnet IPv4 matching
//   "IP_ADDRESS_RANGE" -> Address range IPv4 matching
```

### IPv6 Client Address Assignment

```ts
{
  dhcpConfiguration?: DHCP Configuration for IPv6 Network
  slaacEnabled: boolean
}
```

### IPv6 matching

```ts
{
  type: string
}
// variants, chosen by "type":
//   "IP_ADDRESS" -> Address IPv6 matching
//   "SUBNET" -> Subnet IPv6 matching
```

### IPv6 Static Configuration

```ts
Network IPv6 Configuration & {
  hostIpAddress?: string
  prefixLength?: integer<int32> (min=64, max=127)
}
```

### LAG details

```ts
{
  type: string
  id: string<uuid>
  metadata: User defined entity metadata
}
// variants, chosen by "type":
//   "LOCAL" -> IntegrationLocalLagGlobalDto
//   "SWITCH_STACK" -> IntegrationSwitchStackLagGlobalDto
//   "MULTI_CHASSIS" -> IntegrationMcLagGlobalDto
```

### Latest statistics for a device

```ts
{
  uptimeSec?: integer<int64>
  lastHeartbeatAt?: string<date-time>
  nextHeartbeatAt?: string<date-time>
  loadAverage1Min?: number<double>
  loadAverage5Min?: number<double>
  loadAverage15Min?: number<double>
  cpuUtilizationPct?: number<double>
  memoryUtilizationPct?: number<double>
  uplink?: Latest statistics for a device uplink interface
  interfaces: Latest statistics for device interfaces
}
```

### Latest statistics for a device uplink interface

```ts
{
  txRateBps?: integer<int64>
  rxRateBps?: integer<int64>
}
```

### Latest statistics for device interfaces

```ts
{
  radios?: Latest statistics for wireless radio[]
}
```

### Latest statistics for wireless radio

```ts
{
  frequencyGHz: 0.9 | 2.4 | 5 | 6 | 60
  txRetriesPct?: number<double>
}
```

### Local client access details

```ts
{
  type: string
}
// variants, chosen by "type":
//   "DEFAULT" -> Default client access details
//   "GUEST" -> Guest access details
```

### Local client access overview

```ts
{
  type: string
}
// variants, chosen by "type":
//   "DEFAULT" -> Default client access overview
//   "GUEST" -> Guest access overview
```

### MAC ACL rule endpoint

```ts
{
  type: string
}
// variants, chosen by "type":
//   "MAC_ADDRESSES" -> IntegrationMacAclRuleMacAddressEndpointFilterDto
```

### mDNS filtering configuration

```ts
{
  mode: string
}
// variants, chosen by "mode":
//   "AUTO" -> IntegrationWifiMdnsProxyAutoConfigurationDto
//   "CUSTOM" -> IntegrationWifiMdnsProxyCustomConfigurationDto
```

### mDNS proxy policy

```ts
{
  action: string
  deviceFilter?: Broadcasting device filter
}
// variants, chosen by "action":
//   "ALLOW" -> IntegrationWifiMdnsProxyAllowPolicyDto
//   "BLOCK" -> IntegrationWifiMdnsProxyBlockPolicyDto
```

### mDNS service

```ts
{
  type: string
}
// variants, chosen by "type":
//   "PREDEFINED" -> IntegrationWifiMdnsProxyPredefinedServiceDto
//   "CUSTOM" -> IntegrationWifiMdnsProxyCustomServiceDto
```

### Multicast filtering policy

```ts
{
  action: string
}
// variants, chosen by "action":
//   "ALLOW" -> IntegrationWifiMulticastFilteringAllowPolicyDto
//   "BLOCK" -> IntegrationWifiMulticastFilteringBlockPolicyDto
```

### NAT Outbound Auto Configuration

```ts
WAN NAT Outbound Configuration & {
  ipAddressSelectionMode?: "MAIN" | "ALL"
}
```

### NAT Outbound Static Configuration

```ts
WAN NAT Outbound Configuration & {
  ipAddressSelectors?: IP address selector[]
}
```

### Network details

```ts
{
  management: string
  id: string<uuid>
  name: string (minLen=1)
  enabled: boolean
  vlanId: integer<int32> (min=1, max=4009)
  metadata: User or system defined or orchestrated entity metadata
  dhcpGuarding?: Network DHCP Guarding
  default: boolean
}
// variants, chosen by "management":
//   "UNMANAGED" -> Unmanaged network details
//   "GATEWAY" -> Gateway managed network details
//   "SWITCH" -> Switch managed network details
```

### Network DHCP Guarding

```ts
{
  trustedDhcpServerIpAddresses: string[]
}
```

### Network IPv6 Configuration

```ts
{
  interfaceType: string
  clientAddressAssignment: IPv6 Client Address Assignment
  routerAdvertisement?: Router advertisement Configuration
  dnsServerIpAddressesOverride?: string[]
  additionalHostIpSubnets?: string[]
}
// variants, chosen by "interfaceType":
//   "PREFIX_DELEGATION" -> Prefix delegation IPv6 Configuration
//   "STATIC" -> IPv6 Static Configuration
```

### Network overview

```ts
{
  management: string
  id: string<uuid>
  name: string
  enabled: boolean
  vlanId: integer<int32> (min=1, max=4009)
  metadata: User or system defined or orchestrated entity metadata
  default: boolean
}
// variants, chosen by "management":
//   "UNMANAGED" -> Unmanaged network overview
//   "GATEWAY" -> Gateway managed network overview
//   "SWITCH" -> Switch managed network overview
```

### Network overview page

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: Network overview[]
}
```

### Network reference detail

```ts
{
  referenceId: string<uuid>
}
```

### Network reference resource

```ts
{
  resourceType: "CLIENT" | "DEVICE" | "STATIC_ROUTE" | "OSPF_ROUTE" | "NEXT_AI" | "WIFI" | "NAT_RULE" | "SD_WAN" | "WAN"
  referenceCount: integer<int32> (min=1)
  references?: Network reference detail[]
}
```

### Network references

```ts
{
  referenceResources: Network reference resource[]
}
```

### Number port matching

```ts
Port matching & {
  value?: integer<int32> (min=1, max=65535)
}
```

### Number range port matching

```ts
Port matching & {
  start?: integer<int32> (min=1, max=65535)
  stop?: integer<int32> (min=1, max=65535)
}
```

### Orchestrated entity metadata

```ts
Entity metadata
```

### Ordered firewall policy IDs

```ts
{
  beforeSystemDefined: string<uuid>[]
  afterSystemDefined: string<uuid>[]
}
```

### Patch firewall policy

```ts
{
  loggingEnabled?: boolean
  reportFlowEnabled?: boolean
}
```

### Port action request

```ts
{
  action: string
}
// variants, chosen by "action":
//   "POWER_CYCLE" -> Port PoE power-cycle request
```

### Port matching

```ts
{
  type: string
}
// variants, chosen by "type":
//   "PORT_NUMBER" -> Number port matching
//   "PORT_NUMBER_RANGE" -> Number range port matching
```

### Port overview

```ts
{
  idx: integer<int32> (min=1)
  state: "UP" | "DOWN" | "UNKNOWN"
  connector: "RJ45" | "SFP" | "SFPPLUS" | "SFP28" | "QSFP28"
  maxSpeedMbps: integer<int32>
  speedMbps?: integer<int32>
  poe?: Port PoE overview
}
```

### Port PoE overview

```ts
{
  standard: "802.3af" | "802.3at" | "802.3bt"
  type: "1" | "2" | "3" | "4"
  enabled: boolean
  state: "UP" | "DOWN" | "LIMITED" | "UNKNOWN"
}
```

### Port PoE power-cycle request

```ts
Port action request
```

### Prefix delegation IPv6 Configuration

```ts
Network IPv6 Configuration & {
  prefixDelegationWanInterfaceId?: string<uuid>
}
```

### PXE Configuration

```ts
{
  serverIpAddress: string
  filename: string (minLen=1)
}
```

### Radius Profile Overview

```ts
{
  id: string<uuid>
  name: string (minLen=1)
  metadata: User or system defined or derived entity metadata
}
```

### Radius Profile Overview Page

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: Radius Profile Overview[]
}
```

### Router advertisement Configuration

```ts
{
  priority: "LOW" | "MEDIUM" | "HIGH"
}
```

### Site overview

```ts
{
  id: string<uuid>
  internalReference: string
  name: string
}
```

### Site overview page

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: Site overview[]
}
```

### Site-to-site VPN tunnel metadata

```ts
{
  origin: string
}
// variants, chosen by "origin":
//   "USER_DEFINED" -> User defined entity metadata
//   "DERIVED" -> IntegrationDerivedSiteToSiteTunnelMetadata
```

### Site-to-site VPN tunnel overview

```ts
{
  type: string
  id: string<uuid>
  name: string
  metadata: Site-to-site VPN tunnel metadata
}
// variants, chosen by "type":
//   "OPENVPN" -> IntegrationSiteToSiteOpenVpnTunnelOverviewDto
//   "IPSEC" -> IntegrationSiteToSiteIpsecTunnelOverviewDto
//   "WIREGUARD" -> IntegrationSiteToSiteWireguardTunnelOverviewDto
```

### Subnet IPv4 matching

```ts
IPv4 matching & {
  value?: string
}
```

### Subnet IPv6 matching

```ts
IPv6 matching & {
  value?: string
}
```

### Switch Managed IPv4 Configuration

```ts
{
  autoScaleEnabled: boolean
  hostIpAddress: string
  prefixLength: integer<int32> (min=8, max=30)
  additionalHostIpSubnets?: string[]
  dhcpConfiguration?: Switch Managed IPv4 DHCP Configuration
}
```

### Switch Managed IPv4 DHCP Configuration

```ts
{
  mode: string
}
// variants, chosen by "mode":
//   "SERVER" -> IPv4 DHCP Server Configuration
//   "RELAY" -> IPv4 DHCP Relay Configuration
```

### Switch managed network details

```ts
Network details & {
  isolationEnabled?: boolean
  cellularBackupEnabled?: boolean
  deviceId?: string<uuid>
  ipv4Configuration?: Switch Managed IPv4 Configuration
}
```

### Switch managed network overview

```ts
Network overview & {
  deviceId?: string<uuid>
}
```

### Switching feature overview

```ts
{
  lags: IntegrationLocalLagLocalDto[]
}
```

### System defined entity metadata

```ts
Entity metadata
```

### Teleport client (connection) details

```ts
{
  id: string<uuid>
  name: string
  connectedAt?: string<date-time>
  ipAddress?: string
  access: Teleport client access details
}
```

### Teleport client (connection) overview

```ts
Client overview & {
  access?: Teleport client access overview
}
```

### Teleport client access details

```ts
{
  type: string
}
// variants, chosen by "type":
//   "DEFAULT" -> Default client access details
```

### Teleport client access overview

```ts
{
  type: string
}
// variants, chosen by "type":
//   "DEFAULT" -> Default client access overview
```

### Traffic matching list

```ts
{
  type: string
  id: string<uuid>
  name: string (minLen=1)
}
// variants, chosen by "type":
//   "PORTS" -> IntegrationPortTrafficMatchingListDto
//   "IPV4_ADDRESSES" -> IntegrationIpV4TrafficMatchingListDto
//   "IPV6_ADDRESSES" -> IntegrationIpV6TrafficMatchingListDto
```

### Traffic matching lists page

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: Traffic matching list[]
}
```

### Unmanaged network details

```ts
Network details
```

### Unmanaged network overview

```ts
Network overview
```

### User defined entity metadata

```ts
Entity metadata & User or system defined entity metadata & User defined or derived entity metadata & User or system defined or orchestrated entity metadata & User or orchestrated entity metadata & User or derived or orchestrated entity metadata & Site-to-site VPN tunnel metadata
```

### User defined or derived entity metadata

```ts
{
  origin: string
}
// variants, chosen by "origin":
//   "USER_DEFINED" -> User defined entity metadata
//   "DERIVED" -> Derived entity metadata
```

### User or derived or orchestrated entity metadata

```ts
{
  origin: string
}
// variants, chosen by "origin":
//   "USER_DEFINED" -> User defined entity metadata
//   "DERIVED" -> Derived entity metadata
//   "ORCHESTRATED" -> Orchestrated entity metadata
```

### User or orchestrated entity metadata

```ts
{
  origin: string
}
// variants, chosen by "origin":
//   "USER_DEFINED" -> User defined entity metadata
//   "ORCHESTRATED" -> Orchestrated entity metadata
```

### User or system defined entity metadata

```ts
{
  origin: string
}
// variants, chosen by "origin":
//   "USER_DEFINED" -> User defined entity metadata
//   "SYSTEM_DEFINED" -> System defined entity metadata
```

### User or system defined or derived entity metadata

```ts
{
  origin: string
}
// variants, chosen by "origin":
//   "USER_DEFINED" -> User defined entity metadata
//   "SYSTEM_DEFINED" -> System defined entity metadata
//   "DERIVED" -> Derived entity metadata
```

### User or system defined or orchestrated entity metadata

```ts
{
  origin: string
}
// variants, chosen by "origin":
//   "USER_DEFINED" -> User defined entity metadata
//   "SYSTEM_DEFINED" -> System defined entity metadata
//   "ORCHESTRATED" -> Orchestrated entity metadata
```

### Voucher deletion results

```ts
{
  vouchersDeleted?: integer<int64>
}
```

### VPN client (connection) details

```ts
Client details & {
  access?: VPN client access details
}
```

### VPN client (connection) overview

```ts
Client overview & {
  access?: VPN client access overview
}
```

### VPN client access details

```ts
{
  type: string
}
// variants, chosen by "type":
//   "DEFAULT" -> Default client access details
```

### VPN client access overview

```ts
{
  type: string
}
// variants, chosen by "type":
//   "DEFAULT" -> Default client access overview
```

### VPN server overview

```ts
{
  type: string
  id: string<uuid>
  name: string
  enabled: boolean
  metadata: User defined or derived entity metadata
}
// variants, chosen by "type":
//   "OPENVPN" -> IntegrationOpenVpnServerOverviewDto
//   "WIREGUARD" -> IntegrationWireguardServerOverviewDto
//   "L2TP" -> IntegrationL2tpServerOverviewDto
//   "PPTP" -> IntegrationPptpServerOverviewDto
//   "UID" -> IntegrationUidVpnServerOverviewDto
```

### WAN NAT Outbound Configuration

```ts
{
  type: string
  wanInterfaceId: string<uuid>
}
// variants, chosen by "type":
//   "AUTO" -> NAT Outbound Auto Configuration
//   "STATIC" -> NAT Outbound Static Configuration
```

### WAN overview

```ts
{
  id: string<uuid>
  name: string
}
```

### WAN overview page

```ts
{
  offset: integer<int64>
  limit: integer<int32>
  count: integer<int32>
  totalCount: integer<int64>
  data: WAN overview[]
}
```

### Wifi broadcast create or update

```ts
{
  type: string
  name: string
  network?: Wifi network reference
  enabled: boolean
  securityConfiguration: Wifi security configuration detailObject
  broadcastingDeviceFilter?: Broadcasting device filter
  mdnsProxyConfiguration?: mDNS filtering configuration
  multicastFilteringPolicy?: Multicast filtering policy
  multicastToUnicastConversionEnabled: boolean
  clientIsolationEnabled: boolean
  hideName: boolean
  uapsdEnabled: boolean
  channel2gLockedTo6: boolean (default=False)
  dtimPeriod2gLockedTo3: boolean (default=False)
  basicDataRateKbpsByFrequencyGHz?: IntegrationWifiBasicDataRateConfigurationDto
  clientFilteringPolicy?: IntegrationWifiClientFilteringPolicyDto
  blackoutScheduleConfiguration?: Integration blackout schedule configuration
}
// variants, chosen by "type":
//   "STANDARD" -> IntegrationStandardWifiBroadcastCreateUpdateDto
//   "IOT_OPTIMIZED" -> IntegrationIotOptimizedWifiBroadcastCreateUpdateDto
```

### Wifi broadcast details

```ts
{
  type: string
  id: string<uuid>
  name: string
  metadata: User or derived or orchestrated entity metadata
  enabled: boolean
  network?: Wifi network reference
  securityConfiguration: Wifi security configuration detailObject
  broadcastingDeviceFilter?: Broadcasting device filter
  mdnsProxyConfiguration?: mDNS filtering configuration
  multicastFilteringPolicy?: Multicast filtering policy
  multicastToUnicastConversionEnabled: boolean
  clientIsolationEnabled: boolean
  hideName: boolean
  uapsdEnabled: boolean
  channel2gLockedTo6: boolean
  dtimPeriod2gLockedTo3: boolean
  basicDataRateKbpsByFrequencyGHz?: IntegrationWifiBasicDataRateConfigurationDto
  clientFilteringPolicy?: IntegrationWifiClientFilteringPolicyDto
  blackoutScheduleConfiguration?: Integration blackout schedule configuration
}
// variants, chosen by "type":
//   "STANDARD" -> IntegrationStandardWifiBroadcastDetailDto
//   "IOT_OPTIMIZED" -> IntegrationIotOptimizedWifiBroadcastDetailDto
```

### Wifi broadcast overview

```ts
{
  type: string
  id: string<uuid>
  name: string
  enabled: boolean
  metadata: User or derived or orchestrated entity metadata
  network?: Wifi network reference
  securityConfiguration: Wifi security configuration overview
  broadcastingDeviceFilter?: Broadcasting device filter
}
// variants, chosen by "type":
//   "STANDARD" -> IntegrationStandardWifiBroadcastOverviewDto
//   "IOT_OPTIMIZED" -> IntegrationIotOptimizedWifiBroadcastOverviewDto
```

### Wifi hotspot configuration

```ts
{
  type: string
}
// variants, chosen by "type":
//   "CAPTIVE_PORTAL" -> IntegrationWifiCaptivePortalConfigurationDetailDto
//   "PASSPOINT" -> IntegrationWifiPasspointConfigurationDetailDto
```

### Wifi network reference

```ts
{
  type: string
}
// variants, chosen by "type":
//   "NATIVE" -> IntegrationWifiNativeNetworkDto
//   "SPECIFIC" -> IntegrationWifiSpecificNetworkDto
```

### Wifi Radius NAS ID configuration

```ts
{
  type: string
}
// variants, chosen by "type":
//   "DERIVED" -> IntegrationWifiDerivedNasIdDto
//   "USER_DEFINED" -> IntegrationWifiUserDefinedNasIdDto
```

### Wifi security configuration detailObject

```ts
{
  type: string
  radiusConfiguration?: any
}
// variants, chosen by "type":
//   "OPEN" -> IntegrationWifiOpenSecurityConfigurationDetailDto
//   "WPA2_PERSONAL" -> IntegrationWifiWpa2PersonalSecurityConfigurationDetailDto
//   "WPA3_PERSONAL" -> IntegrationWifiWpa3PersonalSecurityConfigurationDetailDto
//   "WPA2_WPA3_PERSONAL" -> IntegrationWifiWpa2Wpa3PersonalSecurityConfigurationDetailDto
//   "WPA2_ENTERPRISE" -> IntegrationWifiWpa2EnterpriseSecurityConfigurationDetailDto
//   "WPA3_ENTERPRISE" -> IntegrationWifiWpa3EnterpriseSecurityConfigurationDetailDto
//   "WPA2_WPA3_ENTERPRISE" -> IntegrationWifiWpa2Wpa3EnterpriseSecurityConfigurationDetailDto
```

### Wifi security configuration overview

```ts
{
  type: string
}
// variants, chosen by "type":
//   "OPEN" -> IntegrationWifiOpenSecurityConfigurationOverviewDto
//   "WPA2_PERSONAL" -> IntegrationWifiWpa2PersonalSecurityConfigurationOverviewDto
//   "WPA3_PERSONAL" -> IntegrationWifiWpa3PersonalSecurityConfigurationOverviewDto
//   "WPA2_WPA3_PERSONAL" -> IntegrationWifiWpa2Wpa3PersonalSecurityConfigurationOverviewDto
//   "WPA2_ENTERPRISE" -> IntegrationWifiWpa2EnterpriseSecurityConfigurationOverviewDto
//   "WPA3_ENTERPRISE" -> IntegrationWifiWpa3EnterpriseSecurityConfigurationOverviewDto
//   "WPA2_WPA3_ENTERPRISE" -> IntegrationWifiWpa2Wpa3EnterpriseSecurityConfigurationOverviewDto
```

### Wired client details

```ts
Client details & {
  macAddress?: string
  uplinkDeviceId?: string<uuid>
  access?: Local client access details
}
```

### Wired client overview

```ts
Client overview & {
  macAddress?: string
  uplinkDeviceId?: string<uuid>
  access?: Local client access overview
}
```

### Wireless client details

```ts
Client details & {
  macAddress?: string
  uplinkDeviceId?: string<uuid>
  access?: Local client access details
}
```

### Wireless client overview

```ts
Client overview & {
  macAddress?: string
  uplinkDeviceId?: string<uuid>
  access?: Local client access overview
}
```

### Wireless radio overview

```ts
{
  wlanStandard: "802.11a" | "802.11b" | "802.11g" | "802.11n" | "802.11ac" | "802.11ax" | "802.11be" | "802.11ah"
  frequencyGHz: 0.9 | 2.4 | 5 | 6 | 60
  txPowerMode: "AUTO" | "LOW" | "MEDIUM" | "HIGH" | "CUSTOM" | "DISABLED"
  channelWidthMHz: integer<int32>
  channel?: integer<int32>
}
```
