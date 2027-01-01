# UniFi Protect Integration API 7.4.119

Generated from the console's own OpenAPI spec ([spec/protect-7.4.119.json](spec/protect-7.4.119.json), prose removed).
Paths are the full URI path after `https://{console}`. The spec and UniFi docs omit the `/proxy/protect/integration` prefix. See [README.md](README.md) for auth, errors and **where reality differs**.

`?` marks an optional field. Capitalised or camelCase type names are defined under [Types](#types).

Request bodies were checked against the server code; see [Checked against the server code](#checked-against-the-server-code) for where the spec is wrong and what it leaves out.

## Checked against the server code

Not from the spec. The 83 route definitions in Protect 7.4.119's server code were compared with the console's spec file, by reading both. **No request was sent to test any of this**, and response bodies were not checked beyond the spec being identical to the console's own copy.

### Where the spec is wrong

| Request | Spec says | Code accepts |
|---|---|---|
| `POST /liveviews`, `PATCH /liveviews/{id}` | The whole `liveview` object, all eight fields required | Exactly `name`, `layout`, `isGlobal`, `slots`, **all four required**, also for `PATCH` |
| `PATCH /sensors/{id}`: `lightSettings`, `humiditySettings`, `temperatureSettings` | `isEnabled`, `margin`, `lowThreshold`, `highThreshold` | No `margin`; sending it is rejected |
| `PATCH /cameras/{id}`: `micVolume` | 0 to 100 | 1 to 100 |

The request blocks below for live views and sensors show what the code accepts. Request bodies reject unknown fields, except the arm profile (`/arm-profiles`) ones, which declare no such restriction.

### Rules the types do not show

- **Live views:** `layout` is 1 to 26. Extra slots are dropped, and missing ones are filled with empty slots (`time`, 10 seconds).
- **Cameras, `PATCH`:** each setting is refused (400) if the camera lacks the feature: `hdrType` needs HDR, `videoMode` must be one the camera lists, `micVolume` needs a microphone that is enabled, `ledSettings` needs a status LED, `lcdMessage` needs an LCD screen. `smartDetectSettings` is checked separately.
- **Sensors, `PATCH`:** for thresholds, low must not exceed high, and high minus low must be more than three times the sensor's `margin`. The current value is used for whichever threshold is not sent. Every ID in `armProfileIds` must exist, and `scheduleMode: "when_armed"` needs at least one arm profile. `scheduleMode: "always"` clears `armProfileIds`. Some sensors refuse all changes but the name (409).
- **External arm profiles, `PATCH`:** at least one field is required. Changing `schedule` or a PIN has an extra permission check.
- **Arm profile enable:** returns 400 until a current profile is set with `PATCH /arm-profiles/settings`.

### Permissions

The key's user needs this access. "Read" and "write" are on the object or kind of object named.

| Routes | Needs |
|---|---|
| Get one: camera, viewer, live view, light, sensor, chime, siren, speaker, fob, relay, bridge, link station, alarm hub | Read |
| `PATCH` on those, and siren, speaker and relay actions, alarm hub output trigger | Write |
| Camera RTSPS stream create and delete, talkback session, disable mic, PTZ, POS transaction | Write on the camera (get RTSPS stream: read) |
| Camera snapshot | Read on the camera, plus live media access to it |
| Create live view | Create on live views |
| NVR, application info, WebSocket subscriptions, list files | Read on the NVR |
| Upload file, alarm manager webhook | Write on the NVR |
| Arm profiles, local and external | Alarm permissions (read, write or arm and disarm, by route) |

The list routes for devices and views, and the user routes, have no permission check in the route itself; the live view list, at least, is filtered to what the user may read.

## Endpoints

| Method | Path | Purpose |
|---|---|---|
| GET | `/proxy/protect/integration/v1/meta/info` | Get application information |
| GET | `/proxy/protect/integration/v1/viewers/{id}` | Get viewer details |
| PATCH | `/proxy/protect/integration/v1/viewers/{id}` | Patch viewer settings |
| GET | `/proxy/protect/integration/v1/viewers` | Get all viewers |
| GET | `/proxy/protect/integration/v1/liveviews/{id}` | Get live view details |
| PATCH | `/proxy/protect/integration/v1/liveviews/{id}` | Patch live view configuration |
| GET | `/proxy/protect/integration/v1/liveviews` | Get all live views |
| POST | `/proxy/protect/integration/v1/liveviews` | Create live view |
| GET | `/proxy/protect/integration/v1/subscribe/devices` | Get update messages about devices |
| GET | `/proxy/protect/integration/v1/subscribe/events` | Get Protect event messages |
| GET | `/proxy/protect/integration/v1/subscribe/updates` | Get update messages for selected models |
| POST | `/proxy/protect/integration/v1/cameras/{id}/ptz/patrol/start/{slot}` | Start a camera PTZ patrol |
| POST | `/proxy/protect/integration/v1/cameras/{id}/ptz/patrol/stop` | Stop active camera PTZ patrol |
| POST | `/proxy/protect/integration/v1/cameras/{id}/ptz/goto/{slot}` | Move PTZ camera to preset |
| POST | `/proxy/protect/integration/v1/alarm-manager/webhook/{id}` | Send a webhook to the alarm manager |
| GET | `/proxy/protect/integration/v1/arm-profiles` | Get all arm profiles |
| POST | `/proxy/protect/integration/v1/arm-profiles` | Create arm profile |
| PATCH | `/proxy/protect/integration/v1/arm-profiles/settings` | Set current arm profile |
| PATCH | `/proxy/protect/integration/v1/arm-profiles/{id}` | Update arm profile |
| DELETE | `/proxy/protect/integration/v1/arm-profiles/{id}` | Delete arm profile |
| POST | `/proxy/protect/integration/v1/arm-profiles/enable` | Enable arm alarm |
| POST | `/proxy/protect/integration/v1/arm-profiles/disable` | Disable arm alarm |
| GET | `/proxy/protect/integration/v1/external/arm-profiles` | Get external arm profiles |
| POST | `/proxy/protect/integration/v1/external/arm-profiles` | Create an external arm profile |
| GET | `/proxy/protect/integration/v1/external/arm-profiles/{id}` | Get an external arm profile |
| PATCH | `/proxy/protect/integration/v1/external/arm-profiles/{id}` | Update an external arm profile |
| DELETE | `/proxy/protect/integration/v1/external/arm-profiles/{id}` | Delete an external arm profile |
| POST | `/proxy/protect/integration/v1/external/arm-profiles/{id}/actions/arm` | Arm an external arm profile |
| POST | `/proxy/protect/integration/v1/external/arm-profiles/{id}/actions/disarm` | Disarm an external arm profile |
| GET | `/proxy/protect/integration/v1/lights/{id}` | Get light details |
| PATCH | `/proxy/protect/integration/v1/lights/{id}` | Patch light settings |
| GET | `/proxy/protect/integration/v1/lights` | Get all lights |
| GET | `/proxy/protect/integration/v1/cameras/{id}` | Get camera details |
| PATCH | `/proxy/protect/integration/v1/cameras/{id}` | Patch camera settings |
| GET | `/proxy/protect/integration/v1/cameras` | Get all cameras |
| POST | `/proxy/protect/integration/v1/cameras/{id}/rtsps-stream` | Create RTSPS streams for camera |
| DELETE | `/proxy/protect/integration/v1/cameras/{id}/rtsps-stream` | Delete camera RTSPS stream |
| GET | `/proxy/protect/integration/v1/cameras/{id}/rtsps-stream` | Get RTSPS streams for camera |
| GET | `/proxy/protect/integration/v1/cameras/{id}/snapshot` | Get camera snapshot |
| POST | `/proxy/protect/integration/v1/cameras/{id}/disable-mic-permanently` | Permanently disable camera microphone |
| POST | `/proxy/protect/integration/v1/cameras/{id}/talkback-session` | Create talkback session for camera |
| GET | `/proxy/protect/integration/v1/sensors/{id}` | Get sensor details |
| PATCH | `/proxy/protect/integration/v1/sensors/{id}` | Patch sensor settings |
| GET | `/proxy/protect/integration/v1/sensors` | Get all sensors |
| GET | `/proxy/protect/integration/v1/sirens/{id}` | Get siren details |
| PATCH | `/proxy/protect/integration/v1/sirens/{id}` | Patch siren settings |
| GET | `/proxy/protect/integration/v1/sirens` | Get all sirens |
| POST | `/proxy/protect/integration/v1/sirens/{id}/play` | Play siren |
| POST | `/proxy/protect/integration/v1/sirens/{id}/stop` | Stop siren |
| POST | `/proxy/protect/integration/v1/sirens/{id}/test-sound` | Test siren sound |
| GET | `/proxy/protect/integration/v1/fobs/{id}` | Get fob details |
| PATCH | `/proxy/protect/integration/v1/fobs/{id}` | Patch fob settings |
| GET | `/proxy/protect/integration/v1/fobs` | Get all fobs |
| GET | `/proxy/protect/integration/v1/relays/{id}` | Get relay details |
| PATCH | `/proxy/protect/integration/v1/relays/{id}` | Patch relay settings |
| GET | `/proxy/protect/integration/v1/relays` | Get all relays |
| POST | `/proxy/protect/integration/v1/relays/{id}/outputs/{outputId}/activate` | Activate relay output |
| GET | `/proxy/protect/integration/v1/speakers/{id}` | Get speaker details |
| PATCH | `/proxy/protect/integration/v1/speakers/{id}` | Patch speaker settings |
| GET | `/proxy/protect/integration/v1/speakers` | Get all speakers |
| POST | `/proxy/protect/integration/v1/speakers/{id}/test-sound` | Test speaker sound |
| POST | `/proxy/protect/integration/v1/speakers/{id}/stop-siren` | Stop speaker siren |
| GET | `/proxy/protect/integration/v1/bridges/{id}` | Get bridge details |
| PATCH | `/proxy/protect/integration/v1/bridges/{id}` | Patch bridge settings |
| GET | `/proxy/protect/integration/v1/bridges` | Get all bridges |
| GET | `/proxy/protect/integration/v1/link-stations/{id}` | Get link station details |
| PATCH | `/proxy/protect/integration/v1/link-stations/{id}` | Patch link station settings |
| GET | `/proxy/protect/integration/v1/link-stations` | Get all link stations |
| GET | `/proxy/protect/integration/v1/alarm-hubs/{id}` | Get alarm hub details |
| PATCH | `/proxy/protect/integration/v1/alarm-hubs/{id}` | Patch alarm hub settings |
| GET | `/proxy/protect/integration/v1/alarm-hubs` | Get all alarm hubs |
| POST | `/proxy/protect/integration/v1/alarm-hubs/{id}/outputs/{outputId}/trigger` | Trigger alarm hub output |
| GET | `/proxy/protect/integration/v1/nvrs` | Get NVR details |
| POST | `/proxy/protect/integration/v1/files/{fileType}` | Upload device asset file |
| GET | `/proxy/protect/integration/v1/files/{fileType}` | Get device asset files |
| GET | `/proxy/protect/integration/v1/chimes/{id}` | Get chime details |
| PATCH | `/proxy/protect/integration/v1/chimes/{id}` | Patch chime settings |
| GET | `/proxy/protect/integration/v1/chimes` | Get all chimes |
| GET | `/proxy/protect/integration/v1/users/{id}` | Get user details |
| GET | `/proxy/protect/integration/v1/users` | Get all users |
| GET | `/proxy/protect/integration/v1/ulp-users/{id}` | Get identity user details |
| GET | `/proxy/protect/integration/v1/ulp-users` | Get all identity users |
| POST | `/proxy/protect/integration/v1/pos/cameras/{id}/transactions` | Ingest a POS transaction |

## Information about application

### GET /proxy/protect/integration/v1/meta/info

Response 200 (application/json):

```ts
{
  applicationVersion: string
}
```

## Viewer information & management

### GET /proxy/protect/integration/v1/viewers/{id}

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
viewer
```

### PATCH /proxy/protect/integration/v1/viewers/{id}

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
{
  name?: string
  liveview?: string | null
}
```

Response 200 (application/json):

```ts
viewer
```

### GET /proxy/protect/integration/v1/viewers

Response 200 (application/json):

```ts
viewer[]
```

## Live view management

Not from the spec: these notes come from reading Protect 7.4.119's server code on a console. Nothing here was tried by changing the console, unless README.md marks it **Tested**.

- **Routes.** The integration API registers only list, get, create and patch for live views. `DELETE /liveviews/{id}` exists only in the private API the web UI uses (`/proxy/protect/api`).
- **Each API key is its own hidden user**, with permissions taken from the key. It is not the account that created the key.
- **Create** makes that user the view's owner. Unless the view is the default one, it also grants them rights to that single view (`liveview:*:{id}`).
- **Patch** requires write permission on the view, and records the key's user as its owner. `isGlobal: true` only lets others read.
- **Create body** accepts `name`, `layout`, `isGlobal` and `slots`, and rejects other fields.
- **A new API key is a new user**, so it cannot change views made with the old one, unless its permissions cover all live views.
- **Deleted keys.** When Protect finds that a key no longer exists, it removes the key's user, and removing a user hands their live views to the console owner. When that cleanup runs was not established.

### GET /proxy/protect/integration/v1/liveviews/{id}

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
liveview
```

### PATCH /proxy/protect/integration/v1/liveviews/{id}

Parameters:
- `id` (path, required): `string`

Request body (application/json), from the server code (the spec shows the whole `liveview`):

```ts
{
  name: string
  layout: number (min=1, max=26)
  isGlobal: boolean
  slots: { cameras: string[], cycleMode: "motion" | "time", cycleInterval: number }[]
}
```

Response 200 (application/json):

```ts
liveview
```

### GET /proxy/protect/integration/v1/liveviews

Response 200 (application/json):

```ts
liveview[]
```

### POST /proxy/protect/integration/v1/liveviews

Request body (application/json), from the server code (the spec shows the whole `liveview`):

```ts
{
  name: string
  layout: number (min=1, max=26)
  isGlobal: boolean
  slots: { cameras: string[], cycleMode: "motion" | "time", cycleInterval: number }[]
}
```

Response 200 (application/json):

```ts
liveview
```

## WebSocket updates

### GET /proxy/protect/integration/v1/subscribe/devices

Response 200 (application/json):

```ts
deviceEvent
```

### GET /proxy/protect/integration/v1/subscribe/events

Response 200 (application/json):

```ts
eventAdd | eventUpdate
```

### GET /proxy/protect/integration/v1/subscribe/updates

Parameters:
- `modelKeys` (query, required): `string (pattern=^(nvr|camera|chime|light|viewer|speaker|bridge|sensor|siren|fob|relay|aiProcessor|aiPort|linkStation|event|externalArmProfile)(,(nvr|camera|chime|light|viewer|speaker|bridge|sensor|siren|fob|relay|aiProcessor|aiPort|linkStation|event|externalArmProfile))*$) | string (pattern=^(nvr|camera|chime|light|viewer|speaker|bridge|sensor|siren|fob|relay|aiProcessor|aiPort|linkStation|event|externalArmProfile)(,(nvr|camera|chime|light|viewer|speaker|bridge|sensor|siren|fob|relay|aiProcessor|aiPort|linkStation|event|externalArmProfile))*$)[]`

Response 200 (application/json):

```ts
modelUpdateEvent
```

## Camera PTZ control & management

### POST /proxy/protect/integration/v1/cameras/{id}/ptz/patrol/start/{slot}

Parameters:
- `id` (path, required): `string`
- `slot` (path, required): `string`

Response 204: no body

### POST /proxy/protect/integration/v1/cameras/{id}/ptz/patrol/stop

Parameters:
- `id` (path, required): `string`

Response 204: no body

### POST /proxy/protect/integration/v1/cameras/{id}/ptz/goto/{slot}

Parameters:
- `id` (path, required): `string`
- `slot` (path, required): `string`

Response 204: no body

## Alarm manager integration

### POST /proxy/protect/integration/v1/alarm-manager/webhook/{id}

Parameters:
- `id` (path, required): `string`

Response 204: no body

Response 400 (application/json):

```ts
idRequiredError
```

## Arm profile management

### GET /proxy/protect/integration/v1/arm-profiles

Response 200 (application/json):

```ts
armProfile[]
```

### POST /proxy/protect/integration/v1/arm-profiles

Request body (application/json):

```ts
{
  name: string (minLen=1, maxLen=255)
  automations: automations
  schedules: schedules
  recordEverything: boolean
  activationDelay: activationDelay
}
```

Response 201 (application/json):

```ts
armProfile
```

### PATCH /proxy/protect/integration/v1/arm-profiles/settings

Request body (application/json):

```ts
{
  armProfileId: string
}
```

Response 204: no body

### PATCH /proxy/protect/integration/v1/arm-profiles/{id}

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
{
  name?: string (minLen=1, maxLen=255)
  automations?: automations
  schedules?: schedules
  recordEverything?: boolean
  activationDelay?: activationDelay
}
```

Response 200 (application/json):

```ts
armProfile
```

### DELETE /proxy/protect/integration/v1/arm-profiles/{id}

Parameters:
- `id` (path, required): `string`

Response 204: no body

### POST /proxy/protect/integration/v1/arm-profiles/enable

Response 204: no body

### POST /proxy/protect/integration/v1/arm-profiles/disable

Response 204: no body

### GET /proxy/protect/integration/v1/external/arm-profiles

Response 200 (application/json):

```ts
externalArmProfiles
```

### POST /proxy/protect/integration/v1/external/arm-profiles

Request body (application/json):

```ts
externalArmProfileRequest
```

Response 201 (application/json):

```ts
externalArmProfile
```

### GET /proxy/protect/integration/v1/external/arm-profiles/{id}

Parameters:
- `id` (path, required): `string (minLen=1, maxLen=64, pattern=^[0-9A-Za-z-]+$)`

Response 200 (application/json):

```ts
externalArmProfile
```

### PATCH /proxy/protect/integration/v1/external/arm-profiles/{id}

Parameters:
- `id` (path, required): `string (minLen=1, maxLen=64, pattern=^[0-9A-Za-z-]+$)`

Request body (application/json):

```ts
externalArmProfilePatch
```

Response 200 (application/json):

```ts
externalArmProfile
```

### DELETE /proxy/protect/integration/v1/external/arm-profiles/{id}

Parameters:
- `id` (path, required): `string (minLen=1, maxLen=64, pattern=^[0-9A-Za-z-]+$)`

Response 204: no body

### POST /proxy/protect/integration/v1/external/arm-profiles/{id}/actions/arm

Parameters:
- `id` (path, required): `string (minLen=1, maxLen=64, pattern=^[0-9A-Za-z-]+$)`

Response 200 (application/json):

```ts
externalArmProfile
```

### POST /proxy/protect/integration/v1/external/arm-profiles/{id}/actions/disarm

Parameters:
- `id` (path, required): `string (minLen=1, maxLen=64, pattern=^[0-9A-Za-z-]+$)`

Response 200 (application/json):

```ts
externalArmProfile
```

## Light information & management

### GET /proxy/protect/integration/v1/lights/{id}

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
light
```

### PATCH /proxy/protect/integration/v1/lights/{id}

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
{
  name?: string
  isLightForceEnabled?: boolean
  lightModeSettings?: lightModeSettings
  lightDeviceSettings?: lightDeviceSettings
}
```

Response 200 (application/json):

```ts
light
```

### GET /proxy/protect/integration/v1/lights

Response 200 (application/json):

```ts
light[]
```

## Camera information & management

### GET /proxy/protect/integration/v1/cameras/{id}

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
camera
```

### PATCH /proxy/protect/integration/v1/cameras/{id}

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
{
  name?: string
  osdSettings?: {
    isNameEnabled?: boolean
    isDateEnabled?: boolean
    isLogoEnabled?: boolean
    isDebugEnabled?: boolean
    overlayLocation?: "topLeft" | "topMiddle" | "topRight" | "bottomLeft" | "bottomMiddle" | "bottomRight"
  }
  ledSettings?: {
    isEnabled?: boolean
    welcomeLed?: boolean
    floodLed?: boolean
  }
  lcdMessage?: lcdMessage
  micVolume?: number (min=0, max=100)
  videoMode?: "default" | "highFps" | "sport" | "slowShutter" | "lprReflex" | "lprNoneReflex" | "antiFlicker"
  hdrType?: "auto" | "on" | "off"
  smartDetectSettings?: {
    objectTypes?: objectTypes
    audioTypes?: audioTypes
  }
}
```

Response 200 (application/json):

```ts
camera
```

### GET /proxy/protect/integration/v1/cameras

Response 200 (application/json):

```ts
camera[]
```

### POST /proxy/protect/integration/v1/cameras/{id}/rtsps-stream

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
{
  qualities: createdQualities
}
```

Response 200 (application/json):

```ts
createdRtspsStreams
```

### DELETE /proxy/protect/integration/v1/cameras/{id}/rtsps-stream

Parameters:
- `id` (path, required): `string`
- `qualities` (query, required): `removedQualities`

Response 204: no body

### GET /proxy/protect/integration/v1/cameras/{id}/rtsps-stream

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
existingRtspsStreams
```

### GET /proxy/protect/integration/v1/cameras/{id}/snapshot

Parameters:
- `id` (path, required): `string`
- `channel` (query): `"main" | "package"`
- `highQuality` (query): `"true" | "false"`

Response 200 (image/jpeg):

```ts
string<binary>
```

Response 503: no body

### POST /proxy/protect/integration/v1/cameras/{id}/disable-mic-permanently

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
camera
```

### POST /proxy/protect/integration/v1/cameras/{id}/talkback-session

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
talkbackSession
```

Response 409: no body

## Sensor information & management

### GET /proxy/protect/integration/v1/sensors/{id}

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
sensor
```

### PATCH /proxy/protect/integration/v1/sensors/{id}

Parameters:
- `id` (path, required): `string`

Request body (application/json); the threshold blocks are from the server code (the spec also lists `margin`):

```ts
{
  name?: string
  lightSettings?: { isEnabled?: boolean, lowThreshold?: number (min=1, max=503192) | null, highThreshold?: number | null }
  humiditySettings?: { isEnabled?: boolean, lowThreshold?: number (min=1, max=99) | null, highThreshold?: number | null }
  temperatureSettings?: { isEnabled?: boolean, lowThreshold?: number (min=-39, max=124) | null, highThreshold?: number | null }
  motionSettings?: motionSettings
  glassBreakSettings?: glassBreakSettings
  scheduleMode?: "always" | "when_armed"
  armProfileIds?: string (maxLen=64)[] | null
  hasCustomSensitivityWhenArmed?: boolean
  alarmSettings?: alarmSettings
}
```

Response 200 (application/json):

```ts
sensor
```

Response 409: no body

### GET /proxy/protect/integration/v1/sensors

Response 200 (application/json):

```ts
sensor[]
```

## Siren information & management

### GET /proxy/protect/integration/v1/sirens/{id}

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
siren
```

### PATCH /proxy/protect/integration/v1/sirens/{id}

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
{
  name?: string
  volume?: integer (min=1, max=100)
  ledSettings?: sirenLedSettingsExternal
}
```

Response 200 (application/json):

```ts
siren
```

### GET /proxy/protect/integration/v1/sirens

Response 200 (application/json):

```ts
siren[]
```

### POST /proxy/protect/integration/v1/sirens/{id}/play

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
{
  duration?: sirenDurationSeconds
}
```

Response 204: no body

### POST /proxy/protect/integration/v1/sirens/{id}/stop

Parameters:
- `id` (path, required): `string`

Response 204: no body

### POST /proxy/protect/integration/v1/sirens/{id}/test-sound

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
{
  volume?: integer (min=1, max=100)
}
```

Response 204: no body

## Fob information & management

### GET /proxy/protect/integration/v1/fobs/{id}

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
fob
```

### PATCH /proxy/protect/integration/v1/fobs/{id}

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
{
  name?: string
}
```

Response 200 (application/json):

```ts
fob
```

### GET /proxy/protect/integration/v1/fobs

Response 200 (application/json):

```ts
fob[]
```

## Relay information & management

### GET /proxy/protect/integration/v1/relays/{id}

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
relay
```

### PATCH /proxy/protect/integration/v1/relays/{id}

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
{
  name?: string
  ledSettings?: {
    isEnabled?: boolean
  }
}
```

Response 200 (application/json):

```ts
relay
```

### GET /proxy/protect/integration/v1/relays

Response 200 (application/json):

```ts
relay[]
```

### POST /proxy/protect/integration/v1/relays/{id}/outputs/{outputId}/activate

Parameters:
- `id` (path, required): `string`
- `outputId` (path, required): `integer (min=0)`

Request body (application/json):

```ts
{
  state?: "on" | "off"
  pulseDuration?: integer (min=0)
}
```

Response 204: no body

Response 503: no body

## Speaker information & management

### GET /proxy/protect/integration/v1/speakers/{id}

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
speaker
```

### PATCH /proxy/protect/integration/v1/speakers/{id}

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
{
  name?: string
  volume?: integer (min=0, max=100)
  micVolume?: integer (min=0, max=100)
  isMicEnabled?: boolean
}
```

Response 200 (application/json):

```ts
speaker
```

### GET /proxy/protect/integration/v1/speakers

Response 200 (application/json):

```ts
speaker[]
```

### POST /proxy/protect/integration/v1/speakers/{id}/test-sound

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
{
  volume?: integer (min=0, max=100)
}
```

Response 204: no body

### POST /proxy/protect/integration/v1/speakers/{id}/stop-siren

Parameters:
- `id` (path, required): `string`

Response 204: no body

Response 400: no body

## Bridge information & management

### GET /proxy/protect/integration/v1/bridges/{id}

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
bridge
```

### PATCH /proxy/protect/integration/v1/bridges/{id}

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
{
  name?: string
}
```

Response 200 (application/json):

```ts
bridge
```

### GET /proxy/protect/integration/v1/bridges

Response 200 (application/json):

```ts
bridge[]
```

## Link station information & management

### GET /proxy/protect/integration/v1/link-stations/{id}

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
linkStation
```

### PATCH /proxy/protect/integration/v1/link-stations/{id}

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
{
  name?: string
}
```

Response 200 (application/json):

```ts
linkStation
```

### GET /proxy/protect/integration/v1/link-stations

Response 200 (application/json):

```ts
linkStation[]
```

## Alarm hub information & management

### GET /proxy/protect/integration/v1/alarm-hubs/{id}

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
linkStation
```

### PATCH /proxy/protect/integration/v1/alarm-hubs/{id}

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
{
  name?: string
}
```

Response 200 (application/json):

```ts
linkStation
```

### GET /proxy/protect/integration/v1/alarm-hubs

Response 200 (application/json):

```ts
linkStation[]
```

### POST /proxy/protect/integration/v1/alarm-hubs/{id}/outputs/{outputId}/trigger

Parameters:
- `id` (path, required): `string`
- `outputId` (path, required): `integer (min=0)`

Request body (application/json):

```ts
{
  enable?: boolean
  delay?: integer (min=0)
  duration?: integer (min=0)
}
```

Response 204: no body

Response 503: no body

## NVR information & management

### GET /proxy/protect/integration/v1/nvrs

Response 200 (application/json):

```ts
nvr
```

## Device asset file management

### POST /proxy/protect/integration/v1/files/{fileType}

Parameters:
- `fileType` (path, required): `"animations"`

Request body (multipart/form-data):

```ts
string<binary>
```

Response 200 (application/json):

```ts
fileSchema
```

### GET /proxy/protect/integration/v1/files/{fileType}

Parameters:
- `fileType` (path, required): `"animations"`

Response 200 (application/json):

```ts
fileSchema[]
```

## Chime information & management

### GET /proxy/protect/integration/v1/chimes/{id}

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
chime
```

### PATCH /proxy/protect/integration/v1/chimes/{id}

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
{
  name?: string
  cameraIds?: string[]
  ringSettings?: ringSettings[]
}
```

Response 200 (application/json):

```ts
chime
```

### GET /proxy/protect/integration/v1/chimes

Response 200 (application/json):

```ts
chime[]
```

## Protect User information

### GET /proxy/protect/integration/v1/users/{id}

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
user
```

### GET /proxy/protect/integration/v1/users

Response 200 (application/json):

```ts
user[]
```

## UniFi Identity User information

### GET /proxy/protect/integration/v1/ulp-users/{id}

Parameters:
- `id` (path, required): `string`

Response 200 (application/json):

```ts
ulpUser
```

### GET /proxy/protect/integration/v1/ulp-users

Response 200 (application/json):

```ts
ulpUser[]
```

## Point of sale event ingestion

### POST /proxy/protect/integration/v1/pos/cameras/{id}/transactions

Parameters:
- `id` (path, required): `string`

Request body (application/json):

```ts
posTransactionRequest
```

Response 200 (application/json):

```ts
posTransactionResponse
```

Response 409: no body

## Types

### activationDelay

```ts
0 | 60000 | 300000 | 600000
```

### aiPort

```ts
{
  id: string
  modelKey: "aiport"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
}
```

### aiPortPartialWithReference

```ts
{
  id: string
  modelKey: "aiport"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
}
```

### aiPortReference

```ts
{
  id: string
  modelKey: "aiport"
}
```

### aiProcessor

```ts
{
  id: string
  modelKey: "aiprocessor"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
}
```

### aiProcessorPartialWithReference

```ts
{
  id: string
  modelKey: "aiprocessor"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
}
```

### aiProcessorReference

```ts
{
  id: string
  modelKey: "aiprocessor"
}
```

### alarmHubBatteryConnectedEvent

```ts
{
  id: string
  modelKey: "event"
  type: "alarmHubBatteryConnected"
  start: number
  end?: number | null
  device: string
}
```

### alarmHubBatteryLowEvent

```ts
{
  id: string
  modelKey: "event"
  type: "alarmHubBatteryLow"
  start: number
  end?: number | null
  device: string
}
```

### alarmHubButtonPressEvent

```ts
{
  id: string
  modelKey: "event"
  type: "alarmHubButtonPress"
  start: number
  end?: number | null
  device: string
  metadata?: {
    pin: {
      text: string
    }
    status: {
      text: string
    }
    button: {
      text: "function" | "alarmHubButton" | "arm" | "disarm" | "night" | "panic" | "left" | "right" | "input1" | "input2" | "main"
    }
    alarmType: {
      text: "smoke" | "CO" | "glassBreak" | "sensorButtonPress" | "tamper" | "short" | "cut"
    }
    deviceId: {
      text: string
    }
    deviceName: {
      text: string
    }
  }
}
```

### alarmHubDeviceTamperEvent

```ts
{
  id: string
  modelKey: "event"
  type: "alarmHubDeviceTamper"
  start: number
  end?: number | null
  device: string
  metadata?: {
    status: {
      text: "tampered" | "restored"
    }
    deviceId: {
      text: string
    }
    deviceName?: {
      text: string
    }
    userName?: string
  }
}
```

### alarmHubEntryClosedEvent

```ts
{
  id: string
  modelKey: "event"
  type: "alarmHubEntryClosed"
  start: number
  end?: number | null
  device: string
  metadata?: {
    pin: {
      text: string
    }
    status: {
      text: string
    }
    deviceId: {
      text: string
    }
    deviceName: {
      text: string
    }
  }
}
```

### alarmHubEntryOpenedEvent

```ts
{
  id: string
  modelKey: "event"
  type: "alarmHubEntryOpened"
  start: number
  end?: number | null
  device: string
  metadata?: {
    pin: {
      text: string
    }
    status: {
      text: string
    }
    deviceId: {
      text: string
    }
    deviceName: {
      text: string
    }
  }
}
```

### alarmHubGlassBreakEvent

```ts
{
  id: string
  modelKey: "event"
  type: "alarmHubGlassBreak"
  start: number
  end?: number | null
  device: string
  metadata?: {
    pin: {
      text: string
    }
    status: {
      text: string
    }
    alarmType: {
      text: "smoke" | "CO" | "glassBreak" | "sensorButtonPress" | "tamper" | "short" | "cut"
    }
    deviceId: {
      text: string
    }
    deviceName: {
      text: string
    }
  }
}
```

### alarmHubMotionEvent

```ts
{
  id: string
  modelKey: "event"
  type: "alarmHubMotion"
  start: number
  end?: number | null
  device: string
  metadata?: {
    pin: {
      text: string
    }
    status: {
      text: string
    }
    deviceId: {
      text: string
    }
    deviceName: {
      text: string
    }
  }
}
```

### alarmHubRelaySwitchedEvent

```ts
{
  id: string
  modelKey: "event"
  type: "alarmHubRelaySwitched"
  start: number
  end?: number | null
  device: string
}
```

### alarmHubSmokeEvent

```ts
{
  id: string
  modelKey: "event"
  type: "alarmHubSmoke"
  start: number
  end?: number | null
  device: string
  metadata?: {
    pin: {
      text: string
    }
    status: {
      text: string
    }
    alarmType: {
      text: "smoke" | "CO" | "glassBreak" | "sensorButtonPress" | "tamper" | "short" | "cut"
    }
    deviceId: {
      text: string
    }
    deviceName: {
      text: string
    }
  }
}
```

### alarmHubStatus

```ts
{
  armed: "on" | "off"
  battery?: {
    charging?: "on" | "off"
    connection?: "connected" | "disconnected"
    voltage?: number
    batteryStatus?: "ok" | "low" | "critical"
  }
  buckboost: "on" | "off"
  connector?: {
    emergency?: {
      +: "connected" | "disconnected"
      -: "connected" | "disconnected"
    }
    12v?: map<string, {
      +: "connected" | "disconnected"
      -: "connected" | "disconnected"
    }>
    relay?: map<string, {
      com: "connected" | "disconnected"
      nc: "connected" | "disconnected"
      no: "connected" | "disconnected"
    }>
    tb?: map<string, {
      +: "connected" | "disconnected"
      -: "connected" | "disconnected"
    }>
    battery?: "connected" | "disconnected"
    poeout?: "connected" | "disconnected"
  }
  cover?: {
    distance?: integer
    status?: "open" | "close"
  }
  deviceTamperStatus?: "tampered" | "restored"
  currentMeterChannelStatus: map<string, {
    criticalAlarm: "normal" | "alert"
    criticalThreshold: number
    value: number
    warningAlarm: "normal" | "alert"
    warningThreshold: number
  }>
  currentMeterStatus: map<string, {
    critical: "normal" | "alert"
    efuse: "normal" | "warning" | "fault"
    enable: "on" | "off"
    powerValid: "normal" | "alert"
    timingControl: "normal" | "alert"
    warning: "normal" | "alert"
  }>
  inputPower?: {
    bt?: "low" | "high"
    typ1?: "low" | "high"
    typ2?: "low" | "high"
  }
  poeout?: {
    connection?: "connected" | "disconnected"
    powerSupply?: "on" | "off"
  }
  powerMeter: map<string, {
    alarm: "normal" | "alert"
    current: number
    efuse: "normal" | "warning" | "fault"
    enable: "on" | "off"
    power: number
    powerThreshold: number
    voltage: number
  }>
  output: map<string, {
    enable: "on" | "off"
    active: "on" | "off"
    status: "wet" | "dry"
    delay?: integer
    duration?: integer
    name?: string
  }>
  input: map<string, {
    enable: "on" | "off"
    type: "no" | "nc"
    eolr: integer (min=0, max=2)
    resistor: number (min=0, max=10)
    status: "normal" | "alarm" | "fault" | "short" | "cut"
    trigger: integer
    name?: string
    inputType?: "MOTION" | "ENTRY" | "SMOKE" | "GLASS_BREAK" | "EMERGENCY_BUTTON"
    allowedArmingProfiles?: string[]
    triggerWhenDisarmed?: "on" | "off"
    triggerOnCurrentArmingProfile?: "on" | "off"
    lastTriggeredAt?: number | null
    cameraId?: string | null
    powerReset?: boolean
  }>
  inputTerminalStatus?: map<string, {
    plusPinStatus: "disabled" | "idle" | "not-connected" | "tamper" | "triggered" | "cut" | "short"
    minusPinStatus: "disabled" | "idle" | "not-connected" | "tamper" | "triggered" | "cut" | "short"
    terminalStatus: "disabled" | "idle" | "not-connected" | "tamper" | "triggered" | "cut" | "short" | "partially-connected"
    idleSubState?: "open" | "closed"
  }>
  outputTerminalStatus?: map<string, {
    pins: {
      no: "disabled" | "idle" | "not-connected" | "tamper" | "triggered" | "cut" | "short"
      com: "disabled" | "idle" | "not-connected" | "tamper" | "triggered" | "cut" | "short"
      nc: "disabled" | "idle" | "not-connected" | "tamper" | "triggered" | "cut" | "short"
    }
    statusLabel: "disabled" | "off" | "active"
    mode: "dry-contact" | "powered-12v"
    efuseAlert: "none" | "high-current" | "over-current"
    wiredPins: ("+" | "-" | "nc" | "no" | "com")[]
  }>
  emergencyTerminalStatus?: {
    plusPinStatus: "disabled" | "idle" | "not-connected" | "tamper" | "triggered" | "cut" | "short"
    minusPinStatus: "disabled" | "idle" | "not-connected" | "tamper" | "triggered" | "cut" | "short"
    terminalStatus: "disabled" | "idle" | "not-connected" | "tamper" | "triggered" | "cut" | "short" | "partially-connected"
    idleSubState?: "open" | "closed"
  }
  auxiliaryPowerTerminalStatus?: map<string, {
    plusPinStatus: "disabled" | "idle" | "not-connected" | "tamper" | "triggered" | "cut" | "short"
    minusPinStatus: "disabled" | "idle" | "not-connected" | "tamper" | "triggered" | "cut" | "short"
    status: "not-connected" | "partially-connected" | "connected"
    currentMa?: number
    loadPercent?: number
  }>
}
```

### alarmHubTamperEvent

```ts
{
  id: string
  modelKey: "event"
  type: "alarmHubTamper"
  start: number
  end?: number | null
  device: string
  metadata?: {
    pin: {
      text: string
    }
    status: {
      text: string
    }
    alarmType: {
      text: "smoke" | "CO" | "glassBreak" | "sensorButtonPress" | "tamper" | "short" | "cut"
    }
    deviceId: {
      text: string
    }
    deviceName: {
      text: string
    }
  }
}
```

### alarmSettings

```ts
{
  isEnabled?: boolean
}
```

### armProfile

```ts
{
  id: string
  name: string (minLen=1, maxLen=255)
  automations: automations
  creator: string | null
  schedules: schedules
  recordEverything: boolean
  activationDelay: activationDelay
  createdAt: number
  updatedAt: number
}
```

### armSchedule

```ts
{
  start: string
  end: string
}
```

### audioTypes

```ts
("alrmSmoke" | "alrmCmonx" | "alrmSiren" | "alrmBabyCry" | "alrmSpeak" | "alrmBark" | "alrmBurglar" | "alrmCarHorn" | "alrmGlassBreak")[]
```

### automations

```ts
string[]
```

### batteryStatus

```ts
{
  percentage?: number | null
  isLow?: boolean
}
```

### bridge

```ts
{
  id: string
  modelKey: "bridge"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  platform: bridgePlatform
  clients: bridgeClients
  maxClients: number
}
```

### bridgeClients

```ts
string[]
```

### bridgePartialWithReference

```ts
{
  id: string
  modelKey: "bridge"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  platform?: bridgePlatform
  clients?: bridgeClients
  maxClients?: number
}
```

### bridgePlatform

```ts
string | null
```

### bridgeReference

```ts
{
  id: string
  modelKey: "bridge"
}
```

### camera

```ts
{
  id: string
  modelKey: "camera"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  isMicEnabled: boolean
  osdSettings: osdSettings
  ledSettings: ledSettings
  lcdMessage: lcdMessageUnion
  micVolume: number (min=0, max=100)
  activePatrolSlot: number | null
  videoMode: "default" | "highFps" | "sport" | "slowShutter" | "lprReflex" | "lprNoneReflex" | "antiFlicker"
  hdrType: "auto" | "on" | "off"
  featureFlags: cameraFeatureFlags
  smartDetectSettings: smartDetectSettings
  hasPackageCamera: boolean
}
```

### cameraDigitalInputChangedEvent

```ts
{
  id: string
  modelKey: "event"
  type: "cameraDigitalInputChanged"
  start: number
  end?: number | null
  device: string
  metadata: {
    inputState: {
      text: "circuitClosed" | "circuitOpen"
    }
    inputToken?: {
      text: string
    }
    inputChannel?: {
      text: string
    }
  }
}
```

### cameraFeatureFlags

```ts
{
  supportFullHdSnapshot: boolean
  hasHdr: boolean
  smartDetectTypes: ("person" | "vehicle" | "package" | "licensePlate" | "face" | "animal")[]
  smartDetectAudioTypes: ("alrmSmoke" | "alrmCmonx" | "alrmSiren" | "alrmBabyCry" | "alrmSpeak" | "alrmBark" | "alrmBurglar" | "alrmCarHorn" | "alrmGlassBreak")[]
  videoModes: ("default" | "highFps" | "homekit" | "sport" | "slowShutter" | "lprReflex" | "lprNoneReflex" | "antiFlicker")[]
  hasMic: boolean
  hasLedStatus: boolean
  hasSpeaker: boolean
}
```

### cameraMotionEvent

```ts
{
  id: string
  modelKey: "event"
  type: "motion"
  start: number
  end?: number | null
  device: string
}
```

### cameraPartialWithReference

```ts
{
  id: string
  modelKey: "camera"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  isMicEnabled?: boolean
  osdSettings?: osdSettings
  ledSettings?: ledSettings
  lcdMessage?: lcdMessageUnion
  micVolume?: number (min=0, max=100)
  activePatrolSlot?: number | null
  videoMode?: "default" | "highFps" | "sport" | "slowShutter" | "lprReflex" | "lprNoneReflex" | "antiFlicker"
  hdrType?: "auto" | "on" | "off"
  featureFlags?: cameraFeatureFlags
  smartDetectSettings?: smartDetectSettings
  hasPackageCamera?: boolean
}
```

### cameraReference

```ts
{
  id: string
  modelKey: "camera"
}
```

### cameraSmartDetectAudioEvent

```ts
{
  id: string
  modelKey: "event"
  type: "smartAudioDetect"
  start: number
  end?: number | null
  device: string
  smartDetectTypes: ("alrmSmoke" | "alrmCmonx" | "alrmSiren" | "alrmBabyCry" | "alrmSpeak" | "alrmBark" | "alrmBurglar" | "alrmCarHorn" | "alrmGlassBreak")[] | null
}
```

### cameraSmartDetectLineEvent

```ts
{
  id: string
  modelKey: "event"
  type: "smartDetectLine"
  start: number
  end?: number | null
  device: string
  smartDetectTypes: ("person" | "vehicle" | "package" | "licensePlate" | "face" | "animal")[] | null
}
```

### cameraSmartDetectLoiterEvent

```ts
{
  id: string
  modelKey: "event"
  type: "smartDetectLoiterZone"
  start: number
  end?: number | null
  device: string
  smartDetectTypes: ("person" | "vehicle" | "package" | "licensePlate" | "face" | "animal")[] | null
}
```

### cameraSmartDetectZoneEvent

```ts
{
  id: string
  modelKey: "event"
  type: "smartDetectZone"
  start: number
  end?: number | null
  device: string
  smartDetectTypes: ("person" | "vehicle" | "package" | "licensePlate" | "face" | "animal")[] | null
}
```

### chime

```ts
{
  id: string
  modelKey: "chime"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  cameraIds: string[]
  ringSettings: ringSettings[]
}
```

### chimePartialWithReference

```ts
{
  id: string
  modelKey: "chime"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  cameraIds?: string[]
  ringSettings?: ringSettings[]
}
```

### chimeReference

```ts
{
  id: string
  modelKey: "chime"
}
```

### createdQualities

```ts
("high" | "medium" | "low" | "package")[]
```

### createdRtspsStreams

```ts
{
  high?: string<uri>
  medium?: string<uri>
  low?: string<uri>
  package?: string<uri>
}
```

### device

```ts
nvr | camera | chime | light | viewer | speaker | bridge | sensor | siren | fob | relay | aiProcessor | aiPort | linkStation
// variants, chosen by "modelKey":
//   "nvr" -> nvr
//   "camera" -> camera
//   "chime" -> chime
//   "light" -> light
//   "viewer" -> viewer
//   "speaker" -> speaker
//   "bridge" -> bridge
//   "sensor" -> sensor
//   "siren" -> siren
//   "fob" -> fob
//   "relay" -> relay
//   "aiprocessor" -> aiProcessor
//   "aiport" -> aiPort
//   "linkstation" -> linkStation
```

### deviceAdd

```ts
{
  type: "add"
  item: device
}
```

### deviceBulk

```ts
{
  id: string | string[]
  modelKey: "nvr"
  name: string | null
  type: string
  guid: nvrGuid
  mac: string
  featureFlags: nvrFeatureFlags
  doorbellSettings: doorbellSettings
  armMode: nvrArmMode
} | {
  id: string | string[]
  modelKey: "camera"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  isMicEnabled: boolean
  osdSettings: osdSettings
  ledSettings: ledSettings
  lcdMessage: lcdMessageUnion
  micVolume: number (min=0, max=100)
  activePatrolSlot: number | null
  videoMode: "default" | "highFps" | "sport" | "slowShutter" | "lprReflex" | "lprNoneReflex" | "antiFlicker"
  hdrType: "auto" | "on" | "off"
  featureFlags: cameraFeatureFlags
  smartDetectSettings: smartDetectSettings
  hasPackageCamera: boolean
} | {
  id: string | string[]
  modelKey: "chime"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  cameraIds: string[]
  ringSettings: ringSettings[]
} | {
  id: string | string[]
  modelKey: "light"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  lightModeSettings: lightModeSettings
  lightDeviceSettings: lightDeviceSettings
  isDark: boolean
  isLightOn: boolean
  isLightForceEnabled: boolean
  lastMotion: lastMotion
  isPirMotionDetected: boolean
  camera: string | null
} | {
  id: string | string[]
  modelKey: "viewer"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  liveview: string | null
  streamLimit: number
} | {
  id: string | string[]
  modelKey: "speaker"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  volume: integer (min=0, max=100)
  micVolume: integer (min=0, max=100)
  isMicEnabled: boolean
  speakerState: speakerState
  featureFlags: speakerFeatureFlags
} | {
  id: string | string[]
  modelKey: "bridge"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  platform: bridgePlatform
  clients: bridgeClients
  maxClients: number
} | {
  id: string | string[]
  modelKey: "sensor"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  mountType: "door" | "window" | "garage" | "leak" | "none"
  batteryStatus: batteryStatus
  featureFlags?: sensorFeatureFlags
  stats: sensorStats
  lightSettings: lightSettings
  humiditySettings: humiditySettings
  temperatureSettings: temperatureSettings
  isOpened: sensorIsOpened
  openStatusChangedAt: sensorOpenStatusChangedAt
  isMotionDetected: boolean
  motionDetectedAt: sensorMotionDetectedAt
  motionSettings: motionSettings
  glassBreakSettings: glassBreakSettings
  scheduleMode: "always" | "when_armed"
  armProfileIds: sensorArmProfileIds
  hasCustomSensitivityWhenArmed: boolean
  alarmTriggeredAt: sensorAlarmTriggeredAt
  alarmSettings: alarmSettings
  leakDetectedAt: sensorLeakDetectedAt
  externalLeakDetectedAt: sensorExternalLeakDetectedAt
  leakSettings: leakSettings
  tamperingDetectedAt: tamperingDetectedAt
  isMountedIncorrectly: sensorIsMountedIncorrectly
  wirelessConnectionState: wirelessConnectionState
} | {
  id: string | string[]
  modelKey: "siren"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  volume: integer (min=1, max=100)
  ledSettings: sirenLedSettingsExternal
  sirenStatus: sirenStatus
  connectionType: "ucp4" | "lora"
  wirelessConnectionState: wirelessConnectionState
} | {
  id: string | string[]
  modelKey: "fob"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  awayState: "ONLINE" | "RECENTLY_SEEN" | "NO_RECENT_HEARTBEAT" | "DEVICE_LOST"
  buttonLabels: "securityActions" | "positionHint"
  featureFlags: fobFeatureFlags
  armControlSettings: fobArmControlSettings
  keypadSettings: fobKeypadSettings
  wirelessConnectionState: wirelessConnectionState
} | {
  id: string | string[]
  modelKey: "relay"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  ledSettings: relayLedSettings
  outputs: relayOutputs
  inputs: relayInputs
  wirelessConnectionState: wirelessConnectionState
} | {
  id: string | string[]
  modelKey: "aiprocessor"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
} | {
  id: string | string[]
  modelKey: "aiport"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
} | {
  id: string | string[]
  modelKey: "linkstation"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  isAlarmHub: boolean
  ledSettings: linkStationLedSettings
  lastEvent: linkStationLastEvent
  alarmHub?: alarmHubStatus
  threadState: linkStationThreadState
}
```

### deviceBulkPartialWithReference

```ts
{
  id: string | string[]
  modelKey: "nvr"
  name?: string | null
  type?: string
  guid?: nvrGuid
  mac?: string
  featureFlags?: nvrFeatureFlags
  doorbellSettings?: doorbellSettings
  armMode?: nvrArmMode
} | {
  id: string | string[]
  modelKey: "camera"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  isMicEnabled?: boolean
  osdSettings?: osdSettings
  ledSettings?: ledSettings
  lcdMessage?: lcdMessageUnion
  micVolume?: number (min=0, max=100)
  activePatrolSlot?: number | null
  videoMode?: "default" | "highFps" | "sport" | "slowShutter" | "lprReflex" | "lprNoneReflex" | "antiFlicker"
  hdrType?: "auto" | "on" | "off"
  featureFlags?: cameraFeatureFlags
  smartDetectSettings?: smartDetectSettings
  hasPackageCamera?: boolean
} | {
  id: string | string[]
  modelKey: "chime"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  cameraIds?: string[]
  ringSettings?: ringSettings[]
} | {
  id: string | string[]
  modelKey: "light"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  lightModeSettings?: lightModeSettings
  lightDeviceSettings?: lightDeviceSettings
  isDark?: boolean
  isLightOn?: boolean
  isLightForceEnabled?: boolean
  lastMotion?: lastMotion
  isPirMotionDetected?: boolean
  camera?: string | null
} | {
  id: string | string[]
  modelKey: "viewer"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  liveview?: string | null
  streamLimit?: number
} | {
  id: string | string[]
  modelKey: "speaker"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  volume?: integer (min=0, max=100)
  micVolume?: integer (min=0, max=100)
  isMicEnabled?: boolean
  speakerState?: speakerState
  featureFlags?: speakerFeatureFlags
} | {
  id: string | string[]
  modelKey: "bridge"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  platform?: bridgePlatform
  clients?: bridgeClients
  maxClients?: number
} | {
  id: string | string[]
  modelKey: "sensor"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  mountType?: "door" | "window" | "garage" | "leak" | "none"
  batteryStatus?: batteryStatus
  featureFlags?: sensorFeatureFlags
  stats?: sensorStats
  lightSettings?: lightSettings
  humiditySettings?: humiditySettings
  temperatureSettings?: temperatureSettings
  isOpened?: sensorIsOpened
  openStatusChangedAt?: sensorOpenStatusChangedAt
  isMotionDetected?: boolean
  motionDetectedAt?: sensorMotionDetectedAt
  motionSettings?: motionSettings
  glassBreakSettings?: glassBreakSettings
  scheduleMode?: "always" | "when_armed"
  armProfileIds?: sensorArmProfileIds
  hasCustomSensitivityWhenArmed?: boolean
  alarmTriggeredAt?: sensorAlarmTriggeredAt
  alarmSettings?: alarmSettings
  leakDetectedAt?: sensorLeakDetectedAt
  externalLeakDetectedAt?: sensorExternalLeakDetectedAt
  leakSettings?: leakSettings
  tamperingDetectedAt?: tamperingDetectedAt
  isMountedIncorrectly?: sensorIsMountedIncorrectly
  wirelessConnectionState?: wirelessConnectionState
} | {
  id: string | string[]
  modelKey: "siren"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  volume?: integer (min=1, max=100)
  ledSettings?: sirenLedSettingsExternal
  sirenStatus?: sirenStatus
  connectionType?: "ucp4" | "lora"
  wirelessConnectionState?: wirelessConnectionState
} | {
  id: string | string[]
  modelKey: "fob"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  awayState?: "ONLINE" | "RECENTLY_SEEN" | "NO_RECENT_HEARTBEAT" | "DEVICE_LOST"
  buttonLabels?: "securityActions" | "positionHint"
  featureFlags?: fobFeatureFlags
  armControlSettings?: fobArmControlSettings
  keypadSettings?: fobKeypadSettings
  wirelessConnectionState?: wirelessConnectionState
} | {
  id: string | string[]
  modelKey: "relay"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  ledSettings?: relayLedSettings
  outputs?: relayOutputs
  inputs?: relayInputs
  wirelessConnectionState?: wirelessConnectionState
} | {
  id: string | string[]
  modelKey: "aiprocessor"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
} | {
  id: string | string[]
  modelKey: "aiport"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
} | {
  id: string | string[]
  modelKey: "linkstation"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  isAlarmHub?: boolean
  ledSettings?: linkStationLedSettings
  lastEvent?: linkStationLastEvent
  alarmHub?: alarmHubStatus
  threadState?: linkStationThreadState
}
```

### deviceBulkReference

```ts
{
  id: string | string[]
  modelKey: "nvr"
} | {
  id: string | string[]
  modelKey: "camera"
} | {
  id: string | string[]
  modelKey: "chime"
} | {
  id: string | string[]
  modelKey: "light"
} | {
  id: string | string[]
  modelKey: "viewer"
} | {
  id: string | string[]
  modelKey: "speaker"
} | {
  id: string | string[]
  modelKey: "bridge"
} | {
  id: string | string[]
  modelKey: "sensor"
} | {
  id: string | string[]
  modelKey: "siren"
} | {
  id: string | string[]
  modelKey: "fob"
} | {
  id: string | string[]
  modelKey: "relay"
} | {
  id: string | string[]
  modelKey: "aiprocessor"
} | {
  id: string | string[]
  modelKey: "aiport"
} | {
  id: string | string[]
  modelKey: "linkstation"
}
```

### deviceEvent

```ts
deviceAdd | deviceUpdate | deviceRemove | devicesAdd | devicesBulkUpdate | devicesBulkRemove
```

### deviceGuid

```ts
string | null
```

### devicePartialWithReference

```ts
nvrPartialWithReference | cameraPartialWithReference | chimePartialWithReference | lightPartialWithReference | viewerPartialWithReference | speakerPartialWithReference | bridgePartialWithReference | sensorPartialWithReference | sirenPartialWithReference | fobPartialWithReference | relayPartialWithReference | aiProcessorPartialWithReference | aiPortPartialWithReference | linkStationPartialWithReference
// variants, chosen by "modelKey":
//   "nvr" -> nvrPartialWithReference
//   "camera" -> cameraPartialWithReference
//   "chime" -> chimePartialWithReference
//   "light" -> lightPartialWithReference
//   "viewer" -> viewerPartialWithReference
//   "speaker" -> speakerPartialWithReference
//   "bridge" -> bridgePartialWithReference
//   "sensor" -> sensorPartialWithReference
//   "siren" -> sirenPartialWithReference
//   "fob" -> fobPartialWithReference
//   "relay" -> relayPartialWithReference
//   "aiprocessor" -> aiProcessorPartialWithReference
//   "aiport" -> aiPortPartialWithReference
//   "linkstation" -> linkStationPartialWithReference
```

### deviceReference

```ts
nvrReference | cameraReference | chimeReference | lightReference | viewerReference | speakerReference | bridgeReference | sensorReference | sirenReference | fobReference | relayReference | aiProcessorReference | aiPortReference | linkStationReference
// variants, chosen by "modelKey":
//   "nvr" -> nvrReference
//   "camera" -> cameraReference
//   "chime" -> chimeReference
//   "light" -> lightReference
//   "viewer" -> viewerReference
//   "speaker" -> speakerReference
//   "bridge" -> bridgeReference
//   "sensor" -> sensorReference
//   "siren" -> sirenReference
//   "fob" -> fobReference
//   "relay" -> relayReference
//   "aiprocessor" -> aiProcessorReference
//   "aiport" -> aiPortReference
//   "linkstation" -> linkStationReference
```

### deviceRemove

```ts
{
  type: "remove"
  item: deviceReference
}
```

### devicesAdd

```ts
{
  type: "add"
  item: deviceBulk
}
```

### devicesBulkRemove

```ts
{
  type: "remove"
  item: deviceBulkReference
}
```

### devicesBulkUpdate

```ts
{
  type: "update"
  item: deviceBulkPartialWithReference
}
```

### deviceType

```ts
string | null
```

### deviceUpdate

```ts
{
  type: "update"
  item: devicePartialWithReference
}
```

### doorbellSettings

```ts
{
  defaultMessageText?: string
  defaultMessageResetTimeoutMs?: number
  customMessages?: string[]
  customImages?: {
    preview: string
    sprite: string
  }[]
}
```

### enableAt

```ts
"fulltime" | "dark"
```

### event

```ts
ringEvent | sensorExtremeValueEvent | sensorWaterLeakEvent | sensorTamperEvent | sensorBatteryLowEvent | sensorAlarmEvent | sensorVapeEvent | sensorOpenEvent | sensorClosedEvent | sensorSmokeTestEvent | sensorSmokeBatteryLowEvent | sensorSmokeNeedsCleaningEvent | sensorSmokeFaultEvent | sensorCoFaultEvent | sensorSmokeEndOfLifeEvent | sensorMotionEvent | sensorButtonPressedEvent | lightMotionEvent | cameraMotionEvent | cameraSmartDetectAudioEvent | cameraSmartDetectZoneEvent | cameraSmartDetectLineEvent | cameraSmartDetectLoiterEvent | relayInputChangedEvent | cameraDigitalInputChangedEvent | alarmHubMotionEvent | alarmHubEntryOpenedEvent | alarmHubEntryClosedEvent | alarmHubSmokeEvent | alarmHubGlassBreakEvent | alarmHubButtonPressEvent | alarmHubTamperEvent | alarmHubDeviceTamperEvent | alarmHubRelaySwitchedEvent | alarmHubBatteryLowEvent | alarmHubBatteryConnectedEvent | nfcCardScannedEvent | fingerprintIdentifiedEvent
// variants, chosen by "type":
//   "ring" -> ringEvent
//   "sensorExtremeValues" -> sensorExtremeValueEvent
//   "sensorWaterLeak" -> sensorWaterLeakEvent
//   "sensorTamper" -> sensorTamperEvent
//   "sensorBatteryLow" -> sensorBatteryLowEvent
//   "sensorAlarm" -> sensorAlarmEvent
//   "sensorVape" -> sensorVapeEvent
//   "sensorOpened" -> sensorOpenEvent
//   "sensorClosed" -> sensorClosedEvent
//   "sensorSmokeTest" -> sensorSmokeTestEvent
//   "sensorSmokeBatteryLow" -> sensorSmokeBatteryLowEvent
//   "sensorSmokeNeedsCleaning" -> sensorSmokeNeedsCleaningEvent
//   "sensorSmokeFault" -> sensorSmokeFaultEvent
//   "sensorCoFault" -> sensorCoFaultEvent
//   "sensorSmokeEndOfLife" -> sensorSmokeEndOfLifeEvent
//   "sensorMotion" -> sensorMotionEvent
//   "sensorButtonPressed" -> sensorButtonPressedEvent
//   "lightMotion" -> lightMotionEvent
//   "motion" -> cameraMotionEvent
//   "smartAudioDetect" -> cameraSmartDetectAudioEvent
//   "smartDetectZone" -> cameraSmartDetectZoneEvent
//   "smartDetectLine" -> cameraSmartDetectLineEvent
//   "smartDetectLoiterZone" -> cameraSmartDetectLoiterEvent
//   "relayInputChanged" -> relayInputChangedEvent
//   "cameraDigitalInputChanged" -> cameraDigitalInputChangedEvent
//   "alarmHubMotion" -> alarmHubMotionEvent
//   "alarmHubEntryOpened" -> alarmHubEntryOpenedEvent
//   "alarmHubEntryClosed" -> alarmHubEntryClosedEvent
//   "alarmHubSmoke" -> alarmHubSmokeEvent
//   "alarmHubGlassBreak" -> alarmHubGlassBreakEvent
//   "alarmHubButtonPress" -> alarmHubButtonPressEvent
//   "alarmHubTamper" -> alarmHubTamperEvent
//   "alarmHubDeviceTamper" -> alarmHubDeviceTamperEvent
//   "alarmHubRelaySwitched" -> alarmHubRelaySwitchedEvent
//   "alarmHubBatteryLow" -> alarmHubBatteryLowEvent
//   "alarmHubBatteryConnected" -> alarmHubBatteryConnectedEvent
//   "nfcCardScanned" -> nfcCardScannedEvent
//   "fingerprintIdentified" -> fingerprintIdentifiedEvent
```

### eventAdd

```ts
{
  type: "add"
  item: event
}
```

### eventUpdate

```ts
{
  type: "update"
  item: event
}
```

### existingRtspsStreams

```ts
{
  high?: string<uri> | null<uri>
  medium?: string<uri> | null<uri>
  low?: string<uri> | null<uri>
  package?: string<uri> | null<uri>
}
```

### externalArmProfile

```ts
{
  id: string
  title: string
  alarm_ids: string[]
  created_at: string
  state: "breached" | "breaching" | "armed" | "disarmed" | "arming"
  state_set_at?: string
  state_promotion_due_at?: string
  schedule?: {
    sun?: {
      type: "intervals"
      entries: {
        start: {
          hour: number
          minute: number
        }
        end: {
          hour: number
          minute: number
        }
      }[]
    } | {
      type: "all_day"
    }
    mon?: {
      type: "intervals"
      entries: {
        start: {
          hour: number
          minute: number
        }
        end: {
          hour: number
          minute: number
        }
      }[]
    } | {
      type: "all_day"
    }
    tue?: {
      type: "intervals"
      entries: {
        start: {
          hour: number
          minute: number
        }
        end: {
          hour: number
          minute: number
        }
      }[]
    } | {
      type: "all_day"
    }
    wed?: {
      type: "intervals"
      entries: {
        start: {
          hour: number
          minute: number
        }
        end: {
          hour: number
          minute: number
        }
      }[]
    } | {
      type: "all_day"
    }
    thu?: {
      type: "intervals"
      entries: {
        start: {
          hour: number
          minute: number
        }
        end: {
          hour: number
          minute: number
        }
      }[]
    } | {
      type: "all_day"
    }
    fri?: {
      type: "intervals"
      entries: {
        start: {
          hour: number
          minute: number
        }
        end: {
          hour: number
          minute: number
        }
      }[]
    } | {
      type: "all_day"
    }
    sat?: {
      type: "intervals"
      entries: {
        start: {
          hour: number
          minute: number
        }
        end: {
          hour: number
          minute: number
        }
      }[]
    } | {
      type: "all_day"
    }
  }
  updated_at?: string
  created_by?: string
  updated_by?: string
  active_breach_id?: number
  has_pin?: boolean
  arms_without_pin?: boolean
  skips_pin_lockout?: boolean
  activation_delay?: number (max=3600)
  deactivation_delay?: number (max=3600)
}
```

### externalArmProfilePatch

```ts
{
  title?: string (minLen=1)
  activation_delay?: integer (min=0, max=3600) | null
  deactivation_delay?: integer (min=0, max=3600) | null
  schedule?: {
    sun?: {
      type: "intervals"
      entries: {
        start: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        }
        end: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        } | {
          hour: 24
          minute: 0
        }
      }[]
    } | {
      type: "all_day"
    }
    mon?: {
      type: "intervals"
      entries: {
        start: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        }
        end: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        } | {
          hour: 24
          minute: 0
        }
      }[]
    } | {
      type: "all_day"
    }
    tue?: {
      type: "intervals"
      entries: {
        start: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        }
        end: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        } | {
          hour: 24
          minute: 0
        }
      }[]
    } | {
      type: "all_day"
    }
    wed?: {
      type: "intervals"
      entries: {
        start: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        }
        end: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        } | {
          hour: 24
          minute: 0
        }
      }[]
    } | {
      type: "all_day"
    }
    thu?: {
      type: "intervals"
      entries: {
        start: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        }
        end: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        } | {
          hour: 24
          minute: 0
        }
      }[]
    } | {
      type: "all_day"
    }
    fri?: {
      type: "intervals"
      entries: {
        start: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        }
        end: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        } | {
          hour: 24
          minute: 0
        }
      }[]
    } | {
      type: "all_day"
    }
    sat?: {
      type: "intervals"
      entries: {
        start: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        }
        end: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        } | {
          hour: 24
          minute: 0
        }
      }[]
    } | {
      type: "all_day"
    }
  } | null
  alarm_ids?: string (minLen=1)[] | null
  pin_code?: string (minLen=4, maxLen=6, pattern=^\d{4,6}$) | null
  pin_codes?: {
    title: string (minLen=1, maxLen=100, pattern=\S)
    code: string (minLen=4, maxLen=4, pattern=^\d{4}$)
  }[] | null
}
```

### externalArmProfileRequest

```ts
{
  title: string (minLen=1)
  activation_delay?: integer (min=0, max=3600)
  deactivation_delay?: integer (min=0, max=3600)
  schedule?: {
    sun?: {
      type: "intervals"
      entries: {
        start: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        }
        end: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        } | {
          hour: 24
          minute: 0
        }
      }[]
    } | {
      type: "all_day"
    }
    mon?: {
      type: "intervals"
      entries: {
        start: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        }
        end: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        } | {
          hour: 24
          minute: 0
        }
      }[]
    } | {
      type: "all_day"
    }
    tue?: {
      type: "intervals"
      entries: {
        start: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        }
        end: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        } | {
          hour: 24
          minute: 0
        }
      }[]
    } | {
      type: "all_day"
    }
    wed?: {
      type: "intervals"
      entries: {
        start: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        }
        end: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        } | {
          hour: 24
          minute: 0
        }
      }[]
    } | {
      type: "all_day"
    }
    thu?: {
      type: "intervals"
      entries: {
        start: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        }
        end: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        } | {
          hour: 24
          minute: 0
        }
      }[]
    } | {
      type: "all_day"
    }
    fri?: {
      type: "intervals"
      entries: {
        start: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        }
        end: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        } | {
          hour: 24
          minute: 0
        }
      }[]
    } | {
      type: "all_day"
    }
    sat?: {
      type: "intervals"
      entries: {
        start: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        }
        end: {
          hour: integer (min=0, max=23)
          minute: integer (min=0, max=59)
        } | {
          hour: 24
          minute: 0
        }
      }[]
    } | {
      type: "all_day"
    }
  }
  alarm_ids?: string (minLen=1)[]
  pin_code?: string (minLen=4, maxLen=6, pattern=^\d{4,6}$) | null
  pin_codes?: {
    title: string (minLen=1, maxLen=100, pattern=\S)
    code: string (minLen=4, maxLen=4, pattern=^\d{4}$)
  }[] | null
}
```

### externalArmProfiles

```ts
externalArmProfile[]
```

### fileSchema

```ts
{
  name: string
  type: "animations"
  originalName?: string
  path: string
}
```

### fingerprintIdentifiedEvent

```ts
{
  id: string
  modelKey: "event"
  type: "fingerprintIdentified"
  start: number
  end?: number | null
  device: string
  metadata: fingerprintMetadata
}
```

### fingerprintMetadata

```ts
{
  fingerprint: {
    ulpId: string | null
  }
}
```

### fob

```ts
{
  id: string
  modelKey: "fob"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  awayState: "ONLINE" | "RECENTLY_SEEN" | "NO_RECENT_HEARTBEAT" | "DEVICE_LOST"
  buttonLabels: "securityActions" | "positionHint"
  featureFlags: fobFeatureFlags
  armControlSettings: fobArmControlSettings
  keypadSettings: fobKeypadSettings
  wirelessConnectionState: wirelessConnectionState
}
```

### fobArmControlSettings

```ts
{
  enabled: boolean
  armProfileId: string | null
  nightProfileId: string | null
}
```

### fobButtons

```ts
("function" | "alarmHubButton" | "arm" | "disarm" | "night" | "panic" | "left" | "right" | "input1" | "input2" | "main")[]
```

### fobFeatureFlags

```ts
{
  buttons: fobButtons
  hasKeypad: boolean
}
```

### fobKeypadSettings

```ts
{
  beepEnabled: boolean
  beepVolume: integer (min=0, max=100)
  armIndicatorEnabled: boolean
  armIndicatorInterval: integer (min=1, max=60)
  armIndicatorBrightness: integer (min=1, max=100)
  nightIndicatorEnabled: boolean
  nightIndicatorInterval: integer (min=1, max=60)
  nightIndicatorBrightness: integer (min=1, max=100)
}
```

### fobPartialWithReference

```ts
{
  id: string
  modelKey: "fob"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  awayState?: "ONLINE" | "RECENTLY_SEEN" | "NO_RECENT_HEARTBEAT" | "DEVICE_LOST"
  buttonLabels?: "securityActions" | "positionHint"
  featureFlags?: fobFeatureFlags
  armControlSettings?: fobArmControlSettings
  keypadSettings?: fobKeypadSettings
  wirelessConnectionState?: wirelessConnectionState
}
```

### fobReference

```ts
{
  id: string
  modelKey: "fob"
}
```

### glassBreakSettings

```ts
{
  isEnabled?: boolean
  sensitivity?: number (min=0, max=100)
  sensitivityWhenArmed?: number (min=0, max=100)
}
```

### humiditySettings

```ts
{
  isEnabled?: boolean
  margin?: number
  lowThreshold?: number (min=1, max=99) | null (min=1, max=99)
  highThreshold?: number | null
}
```

### idRequiredError

```ts
{
  error: string
  name: string
  cause?: object
}
```

### integrationExternalArmProfile

```ts
{
  id: string
  modelKey: "externalArmProfile"
  title: string
  alarm_ids: string[]
  created_at: string
  state: "disarmed" | "arming" | "armed" | "breaching" | "breached"
  state_set_at?: string | null
  state_promotion_due_at?: string | null
  activation_delay?: number | null
  deactivation_delay?: number | null
  schedule?: integrationExternalProfileSchedule | null
  updated_at?: string | null
  created_by?: string | null
  updated_by?: string | null
  active_breach_id?: number | null
  has_pin?: boolean
  arms_without_pin?: boolean
  skips_pin_lockout?: boolean
}
```

### integrationExternalArmProfileAdd

```ts
{
  type: "add"
  item: integrationExternalArmProfile
}
```

### integrationExternalArmProfileEvent

```ts
integrationExternalArmProfileAdd | integrationExternalArmProfileUpdate | integrationExternalArmProfileRemove
// variants, chosen by "type":
//   "add" -> integrationExternalArmProfileAdd
//   "update" -> integrationExternalArmProfileUpdate
//   "remove" -> integrationExternalArmProfileRemove
```

### integrationExternalArmProfilePartialWithReference

```ts
{
  id: string
  modelKey: "externalArmProfile"
  title?: string
  alarm_ids?: string[]
  created_at?: string
  state?: "disarmed" | "arming" | "armed" | "breaching" | "breached"
  state_set_at?: string | null
  state_promotion_due_at?: string | null
  activation_delay?: number | null
  deactivation_delay?: number | null
  schedule?: integrationExternalProfileSchedule | null
  updated_at?: string | null
  created_by?: string | null
  updated_by?: string | null
  active_breach_id?: number | null
  has_pin?: boolean
  arms_without_pin?: boolean
  skips_pin_lockout?: boolean
}
```

### integrationExternalArmProfileReference

```ts
integrationExternalArmProfile
```

### integrationExternalArmProfileRemove

```ts
{
  type: "remove"
  item: integrationExternalArmProfileReference
}
```

### integrationExternalArmProfileUpdate

```ts
{
  type: "update"
  item: integrationExternalArmProfilePartialWithReference
}
```

### integrationExternalProfileAllDay

```ts
{
  type: "all_day"
}
```

### integrationExternalProfileInterval

```ts
{
  start: integrationExternalProfileTime
  end: integrationExternalProfileTime
}
```

### integrationExternalProfileIntervals

```ts
{
  type: "intervals"
  entries: integrationExternalProfileInterval[]
}
```

### integrationExternalProfileSchedule

```ts
{
  sun?: integrationExternalProfileIntervals | integrationExternalProfileAllDay
  mon?: integrationExternalProfileIntervals | integrationExternalProfileAllDay
  tue?: integrationExternalProfileIntervals | integrationExternalProfileAllDay
  wed?: integrationExternalProfileIntervals | integrationExternalProfileAllDay
  thu?: integrationExternalProfileIntervals | integrationExternalProfileAllDay
  fri?: integrationExternalProfileIntervals | integrationExternalProfileAllDay
  sat?: integrationExternalProfileIntervals | integrationExternalProfileAllDay
}
```

### integrationExternalProfileTime

```ts
{
  hour: number
  minute: number
}
```

### lastMotion

```ts
number | null
```

### lcdMessage

```ts
{
  type: "DO_NOT_DISTURB"
  resetAt?: number | null
} | {
  type: "LEAVE_PACKAGE_AT_DOOR"
  resetAt?: number | null
} | {
  type: "CUSTOM_MESSAGE"
  resetAt?: number | null
  text: string
} | {
  type: "IMAGE"
  resetAt?: number | null
  text: string
}
```

### lcdMessageUnion

```ts
{
  type?: "LEAVE_PACKAGE_AT_DOOR" | "DO_NOT_DISTURB" | "CUSTOM_MESSAGE" | "IMAGE"
  resetAt?: number | null
  text?: string
}
```

### leakSettings

```ts
{
  isInternalEnabled?: boolean
  isExternalEnabled?: boolean
}
```

### ledSettings

```ts
{
  isEnabled: boolean
  welcomeLed: boolean
  floodLed: boolean
}
```

### light

```ts
{
  id: string
  modelKey: "light"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  lightModeSettings: lightModeSettings
  lightDeviceSettings: lightDeviceSettings
  isDark: boolean
  isLightOn: boolean
  isLightForceEnabled: boolean
  lastMotion: lastMotion
  isPirMotionDetected: boolean
  camera: string | null
}
```

### lightDeviceSettings

```ts
{
  isIndicatorEnabled?: boolean
  pirDuration?: number (min=0)
  pirSensitivity?: number (min=0, max=100)
  ledLevel?: number (min=1, max=6)
}
```

### lightMode

```ts
"always" | "motion" | "off"
```

### lightModeSettings

```ts
{
  mode?: lightMode
  enableAt?: enableAt
}
```

### lightMotionEvent

```ts
{
  id: string
  modelKey: "event"
  type: "lightMotion"
  start: number
  device: string
}
```

### lightPartialWithReference

```ts
{
  id: string
  modelKey: "light"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  lightModeSettings?: lightModeSettings
  lightDeviceSettings?: lightDeviceSettings
  isDark?: boolean
  isLightOn?: boolean
  isLightForceEnabled?: boolean
  lastMotion?: lastMotion
  isPirMotionDetected?: boolean
  camera?: string | null
}
```

### lightReference

```ts
{
  id: string
  modelKey: "light"
}
```

### lightSettings

```ts
{
  isEnabled?: boolean
  margin?: number
  lowThreshold?: number (min=1, max=503192) | null (min=1, max=503192)
  highThreshold?: number | null
}
```

### linkStation

```ts
{
  id: string
  modelKey: "linkstation"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  isAlarmHub: boolean
  ledSettings: linkStationLedSettings
  lastEvent: linkStationLastEvent
  alarmHub?: alarmHubStatus
  threadState: linkStationThreadState
}
```

### linkStationLastEvent

```ts
number | null
```

### linkStationLedSettings

```ts
{
  isEnabled: boolean
}
```

### linkStationPartialWithReference

```ts
{
  id: string
  modelKey: "linkstation"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  isAlarmHub?: boolean
  ledSettings?: linkStationLedSettings
  lastEvent?: linkStationLastEvent
  alarmHub?: alarmHubStatus
  threadState?: linkStationThreadState
}
```

### linkStationReference

```ts
{
  id: string
  modelKey: "linkstation"
}
```

### linkStationThreadNetwork

```ts
{
  status: "ready" | "error"
  role: "disabled" | "detached" | "child" | "router" | "leader"
  networkName: string | null
  channel: integer (min=11, max=26) | null (min=11, max=26)
  panId: string (minLen=4, maxLen=4, pattern=^[0-9a-fA-F]+$) | null (minLen=4, maxLen=4, pattern=^[0-9a-fA-F]+$)
  extendedPanId: string (minLen=16, maxLen=16, pattern=^[0-9a-fA-F]+$) | null (minLen=16, maxLen=16, pattern=^[0-9a-fA-F]+$)
  joinedDeviceCount: integer (min=0)
  errorReason: string | null
  lastUpdatedAt: number
}
```

### linkStationThreadState

```ts
{
  network: linkStationThreadNetwork | null
}
```

### liveview

```ts
{
  id: string
  modelKey: "liveview"
  name: string
  isDefault: boolean
  isGlobal: boolean
  owner: string
  layout: number (min=1, max=26)
  slots: {
    cameras: string[]
    cycleMode: "motion" | "time"
    cycleInterval: number
  }[]
}
```

### modelUpdateEvent

```ts
deviceEvent | eventAdd | eventUpdate | integrationExternalArmProfileEvent
```

### motionSettings

```ts
{
  isEnabled?: boolean
  sensitivity?: number (min=0, max=100)
  sensitivityWhenArmed?: number (min=0, max=100)
}
```

### nfcCardScannedEvent

```ts
{
  id: string
  modelKey: "event"
  type: "nfcCardScanned"
  start: number
  end?: number | null
  device: string
  metadata: nfcMetadata
}
```

### nfcMetadata

```ts
{
  nfc: {
    ulpId: string | null
  }
}
```

### nvr

```ts
{
  id: string
  modelKey: "nvr"
  name: string | null
  type: string
  guid: nvrGuid
  mac: string
  featureFlags: nvrFeatureFlags
  doorbellSettings: doorbellSettings
  armMode: nvrArmMode
}
```

### nvrArmMode

```ts
{
  status: "arming" | "armed" | "breach" | "disabled"
  armProfileId: string | null
  armedAt: number | null
  willBeArmedAt: number | null
  breachDetectedAt: number | null
  breachEventCount: number
  breachTriggerEventId: string | null
  breachEventId: string | null
}
```

### nvrFeatureFlags

```ts
{
  useExternalAlarmManager: boolean
}
```

### nvrGuid

```ts
string | null
```

### nvrPartialWithReference

```ts
{
  id: string
  modelKey: "nvr"
  name?: string | null
  type?: string
  guid?: nvrGuid
  mac?: string
  featureFlags?: nvrFeatureFlags
  doorbellSettings?: doorbellSettings
  armMode?: nvrArmMode
}
```

### nvrReference

```ts
{
  id: string
  modelKey: "nvr"
}
```

### objectTypes

```ts
("person" | "vehicle" | "package" | "licensePlate" | "face" | "animal")[]
```

### osdSettings

```ts
{
  isNameEnabled: boolean
  isDateEnabled: boolean
  isLogoEnabled: boolean
  isDebugEnabled: boolean
  overlayLocation: "topLeft" | "topMiddle" | "topRight" | "bottomLeft" | "bottomMiddle" | "bottomRight"
}
```

### posTransactionRequest

```ts
{
  type: "sale" | "refund"
  externalId: string (minLen=1, maxLen=255)
  amount: number (min=0)
  currency?: string (minLen=3, maxLen=3, pattern=^[A-Z]{3}$)
  lineItems?: {
    title: string (minLen=1, maxLen=255)
    quantity: integer (min=1)
  }[]
  location?: {
    id: string (minLen=1, maxLen=255)
    name?: string (minLen=1, maxLen=255)
  }
  paymentTypes?: string (minLen=1, maxLen=255)[]
  timestamp?: integer (min=1)
}
```

### posTransactionResponse

```ts
{
  created: boolean
  eventId?: string
}
```

### relay

```ts
{
  id: string
  modelKey: "relay"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  ledSettings: relayLedSettings
  outputs: relayOutputs
  inputs: relayInputs
  wirelessConnectionState: wirelessConnectionState
}
```

### relayInput

```ts
{
  id: number
  name: relayInputName
  state: relayInputState
  actionTrigger: relayInputActionTrigger
  actionType: relayInputActionType
  actionOutputId: relayInputActionOutputId
}
```

### relayInputActionOutputId

```ts
number | null
```

### relayInputActionTrigger

```ts
"switchedOn" | "switchedOff"
```

### relayInputActionType

```ts
"setOutputOn" | "setOutputOff" | "toggleOutput" | "followInput"
```

### relayInputChangedEvent

```ts
{
  id: string
  modelKey: "event"
  type: "relayInputChanged"
  start: number
  end?: number | null
  device: string
  metadata: {
    inputState: {
      text: "circuitClosed" | "circuitOpen"
    }
    inputChannel: {
      text: string
    }
  }
}
```

### relayInputName

```ts
string | null
```

### relayInputs

```ts
relayInput[]
```

### relayInputState

```ts
"on" | "off"
```

### relayLedSettings

```ts
{
  isEnabled: boolean
}
```

### relayOutput

```ts
{
  id: number
  name: relayOutputName
  type: relayOutputType
  delay: relayOutputDelay
  pulseDuration: relayOutputPulseDuration
  state: relayOutputState
  rebootState: "restore" | "on" | "off"
}
```

### relayOutputDelay

```ts
number | null
```

### relayOutputName

```ts
string | null
```

### relayOutputPulseDuration

```ts
number | null
```

### relayOutputs

```ts
relayOutput[]
```

### relayOutputState

```ts
"on" | "off" | "offOtp"
```

### relayOutputType

```ts
"garageDoor" | "gate" | "valve" | "siren" | "custom"
```

### relayPartialWithReference

```ts
{
  id: string
  modelKey: "relay"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  ledSettings?: relayLedSettings
  outputs?: relayOutputs
  inputs?: relayInputs
  wirelessConnectionState?: wirelessConnectionState
}
```

### relayReference

```ts
{
  id: string
  modelKey: "relay"
}
```

### removedQualities

```ts
("high" | "medium" | "low" | "package")[] | "high" | "medium" | "low" | "package"
```

### ringEvent

```ts
{
  id: string
  modelKey: "event"
  type: "ring"
  start: number
  end?: number | null
  device: string
}
```

### ringSettings

```ts
{
  cameraId: string
  repeatTimes: number (min=1, max=10)
  ringtoneId: string
  volume: number (min=0, max=100)
}
```

### schedules

```ts
armSchedule[]
```

### sensor

```ts
{
  id: string
  modelKey: "sensor"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  mountType: "door" | "window" | "garage" | "leak" | "none"
  batteryStatus: batteryStatus
  featureFlags?: sensorFeatureFlags
  stats: sensorStats
  lightSettings: lightSettings
  humiditySettings: humiditySettings
  temperatureSettings: temperatureSettings
  isOpened: sensorIsOpened
  openStatusChangedAt: sensorOpenStatusChangedAt
  isMotionDetected: boolean
  motionDetectedAt: sensorMotionDetectedAt
  motionSettings: motionSettings
  glassBreakSettings: glassBreakSettings
  scheduleMode: "always" | "when_armed"
  armProfileIds: sensorArmProfileIds
  hasCustomSensitivityWhenArmed: boolean
  alarmTriggeredAt: sensorAlarmTriggeredAt
  alarmSettings: alarmSettings
  leakDetectedAt: sensorLeakDetectedAt
  externalLeakDetectedAt: sensorExternalLeakDetectedAt
  leakSettings: leakSettings
  tamperingDetectedAt: tamperingDetectedAt
  isMountedIncorrectly: sensorIsMountedIncorrectly
  wirelessConnectionState: wirelessConnectionState
}
```

### sensorAlarmEvent

```ts
{
  id: string
  modelKey: "event"
  type: "sensorAlarm"
  start: number
  end?: number | null
  device: string
  metadata: {
    alarmType: {
      text: "smoke" | "CO" | "glassBreak" | "sensorButtonPress" | "tamper" | "short" | "cut"
    }
  }
}
```

### sensorAlarmTriggeredAt

```ts
number | null
```

### sensorArmProfileIds

```ts
string (maxLen=64)[] | null
```

### sensorBatteryLowEvent

```ts
{
  id: string
  modelKey: "event"
  type: "sensorBatteryLow"
  start: number
  end?: number | null
  device: string
  metadata: {
    sensorBatteryPercentage: {
      number: number
    }
  }
}
```

### sensorButtonPressedEvent

```ts
{
  id: string
  modelKey: "event"
  type: "sensorButtonPressed"
  start: number
  end?: number | null
  device: string
  metadata: {
    button: {
      text: "function" | "alarmHubButton" | "arm" | "disarm" | "night" | "panic" | "left" | "right" | "input1" | "input2" | "main"
    }
  }
}
```

### sensorClosedEvent

```ts
{
  id: string
  modelKey: "event"
  type: "sensorClosed"
  start: number
  end?: number | null
  device: string
  metadata: {
    sensorMountType: {
      text: "door" | "window" | "garage" | "leak" | "none"
    }
  }
}
```

### sensorCoFaultEvent

```ts
{
  id: string
  modelKey: "event"
  type: "sensorCoFault"
  start: number
  end?: number | null
  device: string
}
```

### sensorExternalLeakDetectedAt

```ts
number | null
```

### sensorExtremeValueEvent

```ts
{
  id: string
  modelKey: "event"
  type: "sensorExtremeValues"
  start: number
  end?: number | null
  device: string
  metadata: {
    sensorType: {
      text: "temperature" | "light" | "humidity" | "aqi" | "vape" | "tvoc" | "pm1p0" | "pm2p5" | "pm4p0" | "pm10p0" | "nox" | "co2" | "voc"
    }
    sensorValue: {
      text: number
    }
    status: {
      text: "neutral" | "low" | "safe" | "high" | "unknown"
    }
  }
}
```

### sensorFeatureFlags

```ts
{
  temperature?: sensorIntegrationFeatureCapability
  humidity?: sensorIntegrationFeatureCapability
  light?: sensorIntegrationFeatureCapability
  motion?: sensorIntegrationFeatureCapability
  waterLeak?: sensorIntegrationFeatureCapability
  open?: sensorIntegrationFeatureCapability
  tamper?: sensorIntegrationFeatureCapability
  smoke?: sensorIntegrationFeatureCapability
}
```

### sensorIntegrationFeatureCapability

```ts
{
  channelCount: integer
}
```

### sensorIsMountedIncorrectly

```ts
boolean | null
```

### sensorIsOpened

```ts
boolean | null
```

### sensorLeakDetectedAt

```ts
number | null
```

### sensorMotionDetectedAt

```ts
number | null
```

### sensorMotionEvent

```ts
{
  id: string
  modelKey: "event"
  type: "sensorMotion"
  start: number
  end?: number | null
  device: string
}
```

### sensorOpenEvent

```ts
{
  id: string
  modelKey: "event"
  type: "sensorOpened"
  start: number
  end?: number | null
  device: string
  metadata: {
    sensorMountType: {
      text: "door" | "window" | "garage" | "leak" | "none"
    }
  }
}
```

### sensorOpenStatusChangedAt

```ts
number | null
```

### sensorPartialWithReference

```ts
{
  id: string
  modelKey: "sensor"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  mountType?: "door" | "window" | "garage" | "leak" | "none"
  batteryStatus?: batteryStatus
  featureFlags?: sensorFeatureFlags
  stats?: sensorStats
  lightSettings?: lightSettings
  humiditySettings?: humiditySettings
  temperatureSettings?: temperatureSettings
  isOpened?: sensorIsOpened
  openStatusChangedAt?: sensorOpenStatusChangedAt
  isMotionDetected?: boolean
  motionDetectedAt?: sensorMotionDetectedAt
  motionSettings?: motionSettings
  glassBreakSettings?: glassBreakSettings
  scheduleMode?: "always" | "when_armed"
  armProfileIds?: sensorArmProfileIds
  hasCustomSensitivityWhenArmed?: boolean
  alarmTriggeredAt?: sensorAlarmTriggeredAt
  alarmSettings?: alarmSettings
  leakDetectedAt?: sensorLeakDetectedAt
  externalLeakDetectedAt?: sensorExternalLeakDetectedAt
  leakSettings?: leakSettings
  tamperingDetectedAt?: tamperingDetectedAt
  isMountedIncorrectly?: sensorIsMountedIncorrectly
  wirelessConnectionState?: wirelessConnectionState
}
```

### sensorReference

```ts
{
  id: string
  modelKey: "sensor"
}
```

### sensorSmokeBatteryLowEvent

```ts
{
  id: string
  modelKey: "event"
  type: "sensorSmokeBatteryLow"
  start: number
  end?: number | null
  device: string
}
```

### sensorSmokeEndOfLifeEvent

```ts
{
  id: string
  modelKey: "event"
  type: "sensorSmokeEndOfLife"
  start: number
  end?: number | null
  device: string
}
```

### sensorSmokeFaultEvent

```ts
{
  id: string
  modelKey: "event"
  type: "sensorSmokeFault"
  start: number
  end?: number | null
  device: string
}
```

### sensorSmokeNeedsCleaningEvent

```ts
{
  id: string
  modelKey: "event"
  type: "sensorSmokeNeedsCleaning"
  start: number
  end?: number | null
  device: string
}
```

### sensorSmokeTestEvent

```ts
{
  id: string
  modelKey: "event"
  type: "sensorSmokeTest"
  start: number
  end?: number | null
  device: string
  metadata: {
    source?: "remote" | "local"
  }
}
```

### sensorStats

```ts
{
  light?: {
    value?: number | null
    status?: "neutral" | "low" | "safe" | "high" | "unknown"
  }
  humidity?: {
    value?: number | null
    status?: "neutral" | "low" | "safe" | "high" | "unknown"
  }
  temperature?: {
    value?: number | null
    status?: "neutral" | "low" | "safe" | "high" | "unknown"
  }
}
```

### sensorTamperEvent

```ts
{
  id: string
  modelKey: "event"
  type: "sensorTamper"
  start: number
  end?: number | null
  device: string
}
```

### sensorVapeEvent

```ts
{
  id: string
  modelKey: "event"
  type: "sensorVape"
  start: number
  end?: number | null
  device: string
}
```

### sensorWaterLeakEvent

```ts
{
  id: string
  modelKey: "event"
  type: "sensorWaterLeak"
  start: number
  end?: number | null
  device: string
  metadata: {
    sensorMountType: {
      text: "door" | "window" | "garage" | "leak" | "none"
    }
  }
}
```

### signalQuality

```ts
number | null
```

### signalState

```ts
{
  signalQuality: signalQuality
  signalStrength: signalStrength
}
```

### signalStrength

```ts
number | null
```

### siren

```ts
{
  id: string
  modelKey: "siren"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  volume: integer (min=1, max=100)
  ledSettings: sirenLedSettingsExternal
  sirenStatus: sirenStatus
  connectionType: "ucp4" | "lora"
  wirelessConnectionState: wirelessConnectionState
}
```

### sirenDuration

```ts
5000 | 10000 | 20000 | 30000
```

### sirenDurationSeconds

```ts
5 | 10 | 20 | 30
```

### sirenLedSettingsExternal

```ts
{
  isEnabled: boolean
}
```

### sirenPartialWithReference

```ts
{
  id: string
  modelKey: "siren"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  volume?: integer (min=1, max=100)
  ledSettings?: sirenLedSettingsExternal
  sirenStatus?: sirenStatus
  connectionType?: "ucp4" | "lora"
  wirelessConnectionState?: wirelessConnectionState
}
```

### sirenReference

```ts
{
  id: string
  modelKey: "siren"
}
```

### sirenStatus

```ts
{
  isActive: boolean
  activatedAt: sirenStatusActivatedAt
  duration: sirenStatusDuration
}
```

### sirenStatusActivatedAt

```ts
number | null
```

### sirenStatusDuration

```ts
sirenDuration | null
```

### smartDetectSettings

```ts
{
  objectTypes: objectTypes
  audioTypes: audioTypes
}
```

### speaker

```ts
{
  id: string
  modelKey: "speaker"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  volume: integer (min=0, max=100)
  micVolume: integer (min=0, max=100)
  isMicEnabled: boolean
  speakerState: speakerState
  featureFlags: speakerFeatureFlags
}
```

### speakerFeatureFlags

```ts
{
  hasMic: boolean
}
```

### speakerPartialWithReference

```ts
{
  id: string
  modelKey: "speaker"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  volume?: integer (min=0, max=100)
  micVolume?: integer (min=0, max=100)
  isMicEnabled?: boolean
  speakerState?: speakerState
  featureFlags?: speakerFeatureFlags
}
```

### speakerReference

```ts
{
  id: string
  modelKey: "speaker"
}
```

### speakerState

```ts
{
  status: "idle" | "streaming" | "playing" | "tts_playing" | "uploading"
  mode: "listen" | "talk"
}
```

### talkbackSession

```ts
{
  url: string<uri>
  codec: string
  samplingRate: integer
  bitsPerSample: integer
}
```

### tamperingDetectedAt

```ts
number | null
```

### temperatureSettings

```ts
{
  isEnabled?: boolean
  margin?: number
  lowThreshold?: number (min=-39, max=124) | null (min=-39, max=124)
  highThreshold?: number | null
}
```

### ulpUser

```ts
{
  id: string
  firstName: string
  lastName: string
  fullName: string
  email: string
  status: "ACTIVE" | "DEACTIVATED"
  modelKey: "ulpUser"
}
```

### user

```ts
{
  id: string
  name: string
  firstName: string | null
  lastName: string | null
  email: string | null
  ucoreUserId: string | null
  modelKey: "user"
}
```

### viewer

```ts
{
  id: string
  modelKey: "viewer"
  state: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name: string | null
  type: deviceType
  guid: deviceGuid
  mac: string
  liveview: string | null
  streamLimit: number
}
```

### viewerPartialWithReference

```ts
{
  id: string
  modelKey: "viewer"
  state?: "CONNECTED" | "CONNECTING" | "DISCONNECTED"
  name?: string | null
  type?: deviceType
  guid?: deviceGuid
  mac?: string
  liveview?: string | null
  streamLimit?: number
}
```

### viewerReference

```ts
{
  id: string
  modelKey: "viewer"
}
```

### wirelessBatteryPercentage

```ts
number | null
```

### wirelessBatteryStatus

```ts
{
  percentage: wirelessBatteryPercentage
  isLow: boolean
}
```

### wirelessBridgeId

```ts
string | null
```

### wirelessConnectionState

```ts
{
  signalState: signalState
  batteryStatus: wirelessBatteryStatus
  bridge: wirelessBridgeId
}
```
