# Massimo and Home Assistant

How Home Assistant reads and controls the MAX! heating through Massimo:
today with Home Assistant's own MAX! integration and Massimo's LAN proxy,
and later with an integration of Massimo's own (AP HomeAssistant).
Massimo stays where the Cube is handled:
the radio queue and its duty cycle, pairing, week programmes, backups;
Home Assistant is one more client, beside the web UI, the apps and Loxone.

## Today: Home Assistant's MAX! integration through the proxy

Home Assistant ships an integration for the MAX!
Cube, `maxcube` (`eQ-3 MAX!`), configured in YAML only.
It speaks the Cube's LAN protocol on port 62910,
and Massimo's LAN proxy answers it as a Cube ([proxy.md](proxy.md)):
Home Assistant never holds the Cube,
and every write it makes goes through Massimo's queue.

It reads through the proxy only: turning the proxy off, with the setting
`proxy.enabled` or the Cube's `proxy_enabled` ([proxy.md](proxy.md)), stops it.

In Home Assistant's `configuration.yaml`, then restart Home Assistant:

```yaml
maxcube:
  gateways:
    - host: 192.168.1.44   # the proxy's address: MASSIMO_CUBE_<SERIAL>_PROXY
      port: 62910
      scan_interval: 60    # the proxy answers from Massimo's copy
```

- **host** is the address the proxy listens on:
  the Cube's `MASSIMO_CUBE_<SERIAL>_PROXY`,
  or any address of the server's host for a single Cube without one;
  `127.0.0.1` when Home Assistant runs on the same host with the host's network.
- **scan_interval** may be short:
  the proxy answers the poll from Massimo's copy of the Cube (`l:`),
  so a poll costs no radio time; the default is 300 s.
- Each thermostat becomes a `climate` entity,
  each window contact and each battery a `binary_sensor`.
  Devices hidden in Massimo stay hidden (proxy.md, "Hidden devices").
- A setpoint set in Home Assistant is a radio write through Massimo's queue,
  about 1.25 % of the hour's duty cycle, as it is from the web UI.
- Not there: week programmes, Massimo's rooms as one entity,
  pushed changes (Home Assistant polls),
  Massimo's users and roles (the Cube protocol has no sign-in,
  so the proxy's port belongs to the LAN only).

## Coming: Massimo's own integration

A repository of its own,
`metaworx/massimo-homeassistant` (the integration and its card, Apache-2.0),
public, with no release yet.
It talks to Massimo's HTTP API, signed in with an API key:

- a `climate` entity per room, as the web UI's tiles are,
  with presets for the room's eco and comfort temperatures, and boost
  (`{"mode": "boost"}` on the room's setpoint);
- per device, sensors for the valve, the battery, the link and the window;
  the Cube's connection, duty cycle and free memory slots as diagnostics;
- services to write a room's week programme, copy it, and lock thermostats;
- a card that edits the week programme with Massimo's own editor.

What Massimo provides for it, and for every other integration:

- **An API key under the role `integration`**
  ([store.md](store.md) section 6; [api-v1.md](api-v1.md), "Authentication").
  An owner's approval of a new integration gives it,
  unless the owner takes some out,
  every capability of that role:
  `read`, `preferences`, `notifications`, `setpoint`, `lock`, `configure`,
  `rename`, `structure`, `pair`, `discover`, `backup`, `restore`, `repair`,
  `guests`, `cubes`, `cubes.reboot`, `settings`, `update`, `restart`,
  `reboot` and `audit`.
  So it can pair devices, restore a Cube from a backup,
  change the system settings, update the server and reboot the computer.
  It never manages users and passwords (`guests` covers its own guests alone),
  roles, sign-in, integrations or the server's backups.
  The owner does not create that user or its key by hand:
  the API refuses a user of this role made directly
  (`403 role_integration_only`).
  The integration asks for registration (`POST /api/v1/integrations/requests`),
  shows a code, and the owner compares it and approves the request;
  the integration then collects its key
  ([api-v1.md](api-v1.md), "Integrations").
  An integration that registers itself waits under System settings → Integrations;
  approving it, accepting a new installation of it,
  widening its maximum and linking its users to Massimo users ask for your
  password again where you have not entered it in the last 5 minutes
  ([api-v1.md](api-v1.md), "The password asked again").
  Its approval may hold the key to the address the request came from,
  **Take its key only from …**, off by default:
  the key is then refused from any other address,
  so a Home Assistant whose address DHCP may change keeps the switch off,
  or gets a fixed address first ([api-v1.md](api-v1.md), "Tokens").
  A key made by hand takes such a list too (**Only from** under New API key).
- **The event stream with ids** (api-v1.md, "GET …/events"):
  pushed changes, and after a reconnection the events since the last one read,
  or `resync` where the server no longer holds them.
- **The week programme editor as an element**, `<massimo-week-program>`
  (`internal/server/ui/week-program.js`; [ui-internals.md](ui-internals.md)),
  which builds its controls with a kit its host gives it,
  so that the card shows Massimo's editor in Home Assistant's look.

A user of the integration that is linked to a Massimo user limited to
apartments (a guest, say) is limited as that user is:
the call reaches only what the integration and that user both may,
and every route under `/api/v1/cubes` answers `404`,
so such a user finds no Cube
([api-v1.md](api-v1.md), "A scoped user").
Its rooms are reached through its apartments' routes alone
([api-v1.md](api-v1.md), "The apartment's view").

Until it exists, the MAX! integration above covers daily control,
and Massimo's own web UI the week programmes.
