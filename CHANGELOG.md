# Changelog

## 29.12.2026, Version 2.31.1

- fix `ends_on` of a `schedule_layer` on the `ilert_schedule` resource having no effect: it was neither sent to the API nor read back, so the layer never ended and every plan showed the date as a change. Setting, changing and removing it now reaches ilert, and the Terraform export contains it. The API returns the date without seconds, so `2027-03-01T09:00:00` and `2027-03-01T09:00` are the same date and show no diff. A date with a timezone, such as `2027-03-01T09:00:00Z`, was ignored before and is now rejected by the API on apply [#180](https://github.com/iLert/terraform-provider-ilert/pull/180)
- a layer whose `ends_on` has passed, in the timezone of the schedule, stays in the state and shows no diff. The API no longer returns such a layer, and an update no longer sends it, so it is not created again and can stay in the configuration [#180](https://github.com/iLert/terraform-provider-ilert/pull/180)
- **Upgrade note:** the first plan after upgrading can show the removal of an `ends_on` the configuration does not have, for example an end date set in the web app. Earlier versions removed it with the next update of the schedule, whatever that changed, without showing it in the plan. Add the date to the configuration to keep it [#180](https://github.com/iLert/terraform-provider-ilert/pull/180)
- **Upgrade note:** a layer whose configured `ends_on` has already passed is still running, since earlier versions never sent the date. The first apply after upgrading ends it, which can change who is on call. The plan shows it as an added `ends_on`: remove the date or move it before applying to keep the layer running [#180](https://github.com/iLert/terraform-provider-ilert/pull/180)

## 23.11.2026, Version 2.31.0

- add the `ilert_agent` resource and data source, an AI agent with the MCP servers it can call tools on, their tools and the values of tool inputs it is given. Agents are early access: the provider calls the API at `/api/beta/agents` with the `ilert-beta` header it requires there, with `ilert-go` v4.3.0, and it may change or be removed while it is in early access [#174](https://github.com/iLert/terraform-provider-ilert/pull/174)
- the API replaces an agent with what an update sends and clears most of what it leaves out, so the provider reads the agent before every update and sends back what it does not manage: the avatar, the settings the resource has no argument for, such as the additional instructions and the policy for root cause investigations, and the teams, MCP servers and tools while they are not declared, the MCP servers and tools exactly as the API returned them. Like teams, `mcp_server` and `mcp_tool` are managed once a block is declared, so an agent set up in the web app can be taken over in parts [#174](https://github.com/iLert/terraform-provider-ilert/pull/174)
- add the `ilert_credential` resource and data source, a secret ilert uses against another system, such as the token an MCP server of an agent authenticates with. Credentials are early access behind `/api/beta/credentials`, like agents. The API rejects every update of a credential, so every argument replaces it, a changed team included. Terraform deletes the old credential first, so the combinations the API rejects for every account, and the URLs it cannot parse, are checked at plan time before a credential is created or replaced. The secret is never returned, so the state keeps the configured one. A team name is kept as configured, so a team renamed in ilert does not replace the credential [#174](https://github.com/iLert/terraform-provider-ilert/pull/174)
- a credential can be imported without replacing it: the import takes its teams with their names, and with `secret_value` left out of the configuration, and the `host_url` of a `NONE` credential set to its origin, the plan after the import is empty [#174](https://github.com/iLert/terraform-provider-ilert/pull/174)
- add the `ilert_action` resource and data source, an action that calls another system when an alert or incident changes, built from a template ilert maintains or with its own steps. Actions are early access behind `/api/beta/actions`, like agents, and ilert enables them account by account. `config`, `steps`, `field_mapping` and `inbound` are JSON written with `jsonencode`, compared by their content. The API merges an update onto the action, so the provider sends what the configuration leaves out empty, which clears it, and changing `template_key`, `entity_kind` or `dispatch_mode`, which the API cannot change, replaces the action. A template can write values into `config`, so the state holds only the keys the configuration sets, and an update sends the values ilert wrote back. The mirrors of alert actions the API lists among the actions are refused, since deleting one deletes the alert action [#174](https://github.com/iLert/terraform-provider-ilert/pull/174)
- add the `early_access_enabled` provider argument: actions, agents and credentials are disabled by default, and each has to be enabled on its own with its data source, by the path of its API under `/api/beta`, as in `ilert-go`: `early_access_enabled = ["actions", "agents", "credentials"]`. A configuration that uses one that is not enabled fails at plan time, before anything is created, and so does a refresh of one in the state. The argument cannot be set with an environment variable, so the opt-in is part of the configuration, and enabling one API does not enable the next one added. Early access resources may change or be removed, even in a minor version, and the name of an API that leaves early access stays accepted in `early_access_enabled`, without effect [#174](https://github.com/iLert/terraform-provider-ilert/pull/174)
- register actions, agents and credentials for the IaC exporter under the entity types `GLOBAL_ACTION`, `AGENT` and `CUSTOMER_CREDENTIAL`, so it can turn them into Terraform code once it uses this version. An exported credential carries no `secret_value`, and for type `NONE` only the origin of its URL, so its exported configuration takes it over as it is. The exported configuration needs their APIs in `early_access_enabled`, like any other that uses them [#174](https://github.com/iLert/terraform-provider-ilert/pull/174)
- add `auto_raise_alerts` to the `ilert_alert_source` resource, which raises the priority of all pending alerts to high when the support hours begin, for support hours referenced through `support_hours { id = ... }`. The nested `support_hours.auto_raise_alerts` only applies to inline support hours and conflicts with `id`, so it could not be set on referenced support hours. Set to `true` without referenced support hours, it fails at plan time [#175](https://github.com/iLert/terraform-provider-ilert/pull/175)
- fix every apply that updates an alert source with referenced support hours turning off auto raise set in the web app, without the plan showing it: the API sets it from every write, and the provider left it out, which turns it off. Left out of the configuration, `auto_raise_alerts` now holds the value read from ilert, which is sent back with `ilert-go` v4.3.0, and `false` turns it off [#175](https://github.com/iLert/terraform-provider-ilert/pull/175)

## 02.11.2026, Version 2.30.1

- fix adding a branch to a call flow node that already has branches, such as a new option on an `IVR_MENU` node or a new definition and its branch on a `DEFINE_BRANCHES` node: the new branch was sent with an id of 0, which the API rejects on such a node with a 400, `You have provided a branch id 0 in node <id>, which does not exist`, so the branch could only be added in the web app first or by replacing the call flow. A new branch is now sent without an id, with `ilert-go` v4.2.1 [#173](https://github.com/iLert/terraform-provider-ilert/pull/173)
- fix a `PARALLEL_ROUTE_CALL` node without a `call_style` hanging the apply until it timed out, after 10 minutes on a create: the API answers it with a 500, which the provider retries. It now fails on apply before anything is sent, as a `ROUTE_CALL` node without one has since v2.16.4 ([#124](https://github.com/iLert/terraform-provider-ilert/pull/124)). A `call_style` the node type does not take fails the same way instead of with a 400 from the API: `ROUTE_CALL` takes `ORDERED` or `RANDOM`, `PARALLEL_ROUTE_CALL` takes `PARALLEL`, and the docs listed all three for `ROUTE_CALL`. The docs now also list `targets`, `hold_audio_url`, `retries` and `call_timeout_sec` for `PARALLEL_ROUTE_CALL`, which takes them like `ROUTE_CALL` except for `NUMBER` targets [#173](https://github.com/iLert/terraform-provider-ilert/pull/173)
- fix destroying a status page together with its groups failing for some groups with `Could not find status page with id <id>`: the API deletes the groups of a status page along with it, and a group delete answered with a 404 was reported as an error. It now counts as deleted. The configurations the web app exports give each group the id of its page as a number rather than a reference to the page, so Terraform deletes the page and its groups at the same time [#173](https://github.com/iLert/terraform-provider-ilert/pull/173)

## 26.10.2026, Version 2.30.0

- add the `DEFINE_BRANCHES` node to the `ilert_call_flow` resource, with the `definitions` it requires in its `metadata`: 1 to 8 objects with a `branch_name` and the `conditions` that select it. A blank `branch_name` or `conditions`, and a `branch_name` with a single quote or backslash, which the API rejects, fail at plan time. A call flow with such a node, created in the web app or exported to Terraform from it, was rejected at plan time, and the definitions of a branch node were not read into state [#172](https://github.com/iLert/terraform-provider-ilert/pull/172)
- add the `ivy` AI voice model to the `ilert_call_flow` resource. The API accepts it, so a call flow using it in the web app, or exported to Terraform from it, was rejected at plan time [#172](https://github.com/iLert/terraform-provider-ilert/pull/172)
- add the `GRID` page layout to the `ilert_status_page` resource, which the API requires on a status page with more than 100 services. A status page using it, or exported to Terraform from the web app, was rejected at plan time [#172](https://github.com/iLert/terraform-provider-ilert/pull/172)

## 20.10.2026, Version 2.29.1

- fix a permanent diff on every connector credential the API leaves out of its response: `password`, `api_key` and `secret` were read back empty, so every plan showed the configured value as a change and no apply could settle it. The state now keeps the configured credential when the API does not return one, and a credential the API does return still replaces it, as before, so a credential changed outside of Terraform only shows in the plan while the API returns it. A credential the API does not return is imported empty: the first plan after an import shows it as a change, and applying the configuration sets it in ilert [#168](https://github.com/iLert/terraform-provider-ilert/pull/168)
- document the `reroute` alert action: the trigger types and trigger mode it works with, that it takes no connector `id`, an example, and the `172800` limit of `not_resolved_delay_sec` [#169](https://github.com/iLert/terraform-provider-ilert/pull/169)
- fix the `ilert_user` data source returning the username as `first_name` and `last_name`: both were filled from the username instead of the user's first and last name. Anything built from them changes to the actual names on the first plan after upgrading [#171](https://github.com/iLert/terraform-provider-ilert/pull/171)

## 11.10.2026, Version 2.29.0

- add `support_windows` to the `ilert_support_hour` resource: the weekly coverage as up to 84 windows, each covering the time from `from` up to `to`, which can hold what `support_days` cannot: several windows a day, windows across midnight or the weekend, and the whole week. A `to` at or before `from` wraps past Sunday midnight, and a `to` equal to `from` is the whole week. `support_days` is optional now and exactly one of the two is required, so existing configurations keep working unchanged [#166](https://github.com/iLert/terraform-provider-ilert/pull/166)
- **Upgrade note:** the first plan after upgrading can show changes on a support hour whose coverage was changed outside of Terraform into something `support_days` cannot express, for example a second window added to a day in the web app. Earlier versions only read the first window of each day, so the plan stayed clean while the extra coverage kept paging, and applying did not remove it either. Such coverage now reads back as `support_windows`, and applying the configuration replaces it: move it into `support_windows` first to keep it.
- the coverage of a support hour is now always sent as windows, a `support_days` block as one window per day from `start` to `end`, which is the coverage the API built from it before. This makes the configuration authoritative: sent back the per-day view it returned, the API keeps the stored coverage, which is how windows added in the web app survived every apply, and it rejects a changed per-day view of coverage that view cannot express with a 400 [#166](https://github.com/iLert/terraform-provider-ilert/pull/166)
- coverage that fits one window per day is read into whichever of `support_days` and `support_windows` the configuration uses, since the API returns it in its per-day view only. Without a configuration, on import, it is read as `support_days`, and coverage that does not fit as `support_windows` [#166](https://github.com/iLert/terraform-provider-ilert/pull/166)
- `support_windows` is checked at plan time against the way the API returns windows: merged where they overlap or touch, in ascending order of `from`, and the whole week as `MONDAY 00:00` to `MONDAY 00:00`. Written any other way, every plan would show a diff, so the error lists the windows to write instead. Times are `HH:mm` [#166](https://github.com/iLert/terraform-provider-ilert/pull/166)
- a support day that does not end after it starts, such as `09:00` to `09:00`, is now rejected at plan time instead of with a 400 on apply. Sent as a window it would not be rejected but read as the whole week. Support day times keep accepting `8:00` and a zero seconds part, as the API did [#166](https://github.com/iLert/terraform-provider-ilert/pull/166)
- add `support_windows` to the `ilert_support_hour` data source, the complete coverage as windows, also of support hours that fit one window per day [#166](https://github.com/iLert/terraform-provider-ilert/pull/166)
- the inline `support_hours` of an alert source stays one window per day, the API rejects windows there. The docs now point coverage that needs them to an `ilert_support_hour` referenced through `support_hours { id = ... }` [#166](https://github.com/iLert/terraform-provider-ilert/pull/166)
- fix a permanent diff on every alert source `text_template` written with spaces the API drops: the API parses a template, stores only the parsed elements and rebuilds the text from them on every read, so `{{ subject.splitTakeAt(" ", 0) }}` reads back as `{{ subject.splitTakeAt(" ",0) }}` and no apply could settle the diff. Spaces in the arguments of a function call outside of quotes, and whitespace just inside the braces, are now ignored by the plan as well, since the API's parser drops both. Spacing that changes the template still shows: inside a quoted argument, in the text around a variable, or in the path of a function call, since `{{ subject . splitTakeAt(" ",0) }}` is read as a plain variable of that name rather than as the function. Other rewrites, such as the quotes the API adds around bare arguments or the legacy `##` syntax it converts, still show as a change, as before. The state keeps the template the way the API returns it [#167](https://github.com/iLert/terraform-provider-ilert/pull/167)
- fix a permanent diff on the service `alias` written with capitals or surrounding spaces: the API lowercases and trims it, so it never read back the way it was configured. Those differences are now ignored. Only ASCII is compared case-insensitively: the API's lowercasing differs from Go's for some other characters, so a non-ASCII alias has to be written exactly the way the API returns it to plan clean [#167](https://github.com/iLert/terraform-provider-ilert/pull/167)

## 09.10.2026, Version 2.28.0

- bump `ilert-go` to v4.0.0, which splits incidents into operational incidents and status updates. The split changes no resource, data source or state: the only thing the provider takes from it is the list of statuses `ilert_incident_template` validates `status` against, and those four values (`INVESTIGATING`, `IDENTIFIED`, `MONITORING`, `RESOLVED`) are unchanged [#164](https://github.com/iLert/terraform-provider-ilert/pull/164)
- fix `ilert_automation_rule` failing once the service it refers to has labels. The API renders the labels of that service in a shape ilert-go before v4 could not read, so every plan failed with `json: cannot unmarshal array into Go struct field Service.service.labels of type string`, and creating a rule for such a service failed with the same error after the API had already created it: the rule never reached the state, and every retried apply created another one. Rules already in the state read normally again without any migration. Rules a failed create left behind are not in the state, so Terraform does not remove them: delete them in ilert [#164](https://github.com/iLert/terraform-provider-ilert/pull/164)
- **Breaking:** remove the `ilert_uptime_monitor` resource and data source. ilert [discontinued uptime monitoring](https://docs.ilert.com/developer-docs/api-version-history/discontinuation-of-uptime-monitoring) after 30.06.2024 and the API has answered every uptime monitor request with a 404 since, so neither could work anymore: creating an uptime monitor failed on apply, reading the data source failed on plan, and an uptime monitor in the state was dropped from it on refresh. A configuration that still declares one now fails at plan with `Invalid resource type` or `Invalid data source` until it is removed from the configuration. A state that still holds an uptime monitor, which only happens when it was not refreshed since the discontinuation, fails with `no schema available for ilert_uptime_monitor` until the entry is removed with `terraform state rm` [#164](https://github.com/iLert/terraform-provider-ilert/pull/164)
- remove the uptime monitor example, applying it created a user and an escalation policy and then failed [#164](https://github.com/iLert/terraform-provider-ilert/pull/164)

## 25.09.2026, Version 2.27.0

- add the `ilert_account` data source, describing the account the configured credentials belong to: organization name, time zone, language, region, the mobile protection and admin seat purchase settings, the AI mode and the plan the account is subscribed to. It takes no arguments, since the API only ever describes the caller's own account, and its `id` is the account slug rather than a number like every other entity [#163](https://github.com/iLert/terraform-provider-ilert/pull/163)
- the account data source deliberately does not expose whether AI is allowed. The API still returns the legacy `allowAI` flag, but it is derived entirely from the AI mode and missing from the published spec, so `ai_mode` carries the same information through a documented field, with `DISABLED` meaning AI features are turned off [#163](https://github.com/iLert/terraform-provider-ilert/pull/163)
- add the `ilert_call_flow_number` data source, resolving a call flow number of the account by name. These are the numbers assigned to the account, a different entity from the phone numbers ilert sends voice and SMS notifications from. The API matches the value against the phone number first and falls back to the name, so the number itself resolves too, and it omits the `state` when it matched that way [#163](https://github.com/iLert/terraform-provider-ilert/pull/163)
- the call flow number data source deliberately does not expose the call flow a number is assigned to. The API only returns it from the list endpoint, only when it is explicitly included and only for numbers that are in use, so a lookup by name could never populate it and the attribute would read as empty on every number [#163](https://github.com/iLert/terraform-provider-ilert/pull/163)

## 09.09.2026, Version 2.26.0

- add `purchase_seat` to the `ilert_user` resource. Creating a user on an account whose licenses are all in use fails with `QUOTA_EXCEEDED`; with `purchase_seat = true` the API buys a license instead of checking the quota, which charges the account, prorated for the rest of the billing period. The purchase is unconditional, so a user created with the argument set while the account still has free licenses buys one anyway. The argument defaults to `false` and is only read when the user is created, so no existing configuration ever spends money and the opt-in has to be written per user resource, which is the explicit consent for the charge. The account needs an active paid subscription and seat purchase by admins enabled in its billing settings [#161](https://github.com/iLert/terraform-provider-ilert/pull/161)
- add the `ilert_telemetry_source` resource and data source, covering the new telemetry sources API. A telemetry source receives OpenTelemetry data and turns it into ilert services. `type` is `ForceNew`, the API treats the telemetry protocol as immutable after the source was created, and `integration_key` is computed and sensitive [#162](https://github.com/iLert/terraform-provider-ilert/pull/162)
- add `labels`, `icon_url`, `link` and the computed `public_status` to the `ilert_service` resource, and `public_status`, `description`, `icon_url`, `labels` and `link` to the `ilert_service` data source. `link` is a list, not a set: the API preserves the order the links were sent in and displays them in it [#162](https://github.com/iLert/terraform-provider-ilert/pull/162)
- add the `ilert_service_dependency` resource for the edges of the service dependency graph. It is a resource of its own rather than a block on `ilert_service` because the API gives each edge its own id and its own endpoints — the service create and update payloads do not accept dependencies — and its only bulk write replaces every dependency of a service at once, which would drop edges created outside the configuration. Every argument is `ForceNew`, the API has no update for a single edge [#162](https://github.com/iLert/terraform-provider-ilert/pull/162)
- **Upgrade note:** `link` blocks and `icon_url` on a service are owned by Terraform outright, which is not how `team` and `labels` behave. The API clears both whenever the field is absent from an update, so there is no way to leave them alone: omitting them *is* the clear. A service managed by Terraform therefore loses links and an icon set in the web app on the next apply. The first plan after upgrading shows the removal, which it did not before this release — earlier versions never sent either field, so they were cleared silently on every apply. The end state is unchanged, it is now visible in the plan beforehand.
- service and telemetry source `labels` are managed by Terraform only once the attribute is declared, matching the `team` blocks. The API leaves labels untouched when the field is absent from an update, so a configuration that never declared them keeps them unmanaged and they stay out of the state; declaring them makes drift visible in the plan as usual [#162](https://github.com/iLert/terraform-provider-ilert/pull/162)
- the service read now requests the `links` and `publicStatus` includes, and the telemetry source read requests `teams`. Those fields are only part of a response when they are asked for, the same way the heartbeat monitor handles `integrationUrl`, so without the include the API returns `links: null` and every plan would propose deleting links that exist [#162](https://github.com/iLert/terraform-provider-ilert/pull/162)
- the `ilert_service_dependency` `type` argument accepts `HARD` and `SOFT` and defaults to whatever the API applies, which is `HARD`. The field is missing from the published API spec but the API validates it as an enum and returns it on every read; without it a `SOFT` dependency imported into Terraform would silently become `HARD` on the next recreate [#162](https://github.com/iLert/terraform-provider-ilert/pull/162)
- `invalid_after` on `ilert_service_dependency` is read-only. The API documents it as writable but ignores it on create and on the bulk replace, in every date format tried, and always returns null. As a settable argument it would have made every plan want to recreate the dependency forever, since the value could never read back [#162](https://github.com/iLert/terraform-provider-ilert/pull/162)
- the reserved `ilert.com/discovered-by` label the API stamps onto every telemetry source is treated as server-managed: it is stripped from the state and never sent back. It is derived from the source name, so leaving it in state made every plan propose deleting a label the server writes straight back, and renaming a source changed the label on its own [#162](https://github.com/iLert/terraform-provider-ilert/pull/162)
- a telemetry source read that returns no `integration_key` keeps the key already in state instead of emptying it. The API omits the key for users whose API token has no update permission on the source, and dropping it would have shown up as a spurious change [#162](https://github.com/iLert/terraform-provider-ilert/pull/162)

## 17.08.2026, Version 2.25.0

- **Upgrade note:** the teams of a service, heartbeat monitor, escalation policy, support hour, incident template, schedule, status page, event flow and call flow are managed by Terraform only once a `team` block is declared, and removing every block now clears them on the server. The same applies to the escalation policy's deprecated `teams` attribute when the resource's state mirrors those teams into `team`, which is the case for state written by earlier provider versions: deleting the attribute now clears them instead of silently leaving them assigned. A resource created with this version through `teams` does not mirror them into `team`, so deleting the attribute leaves the teams assigned; declare `team` blocks to manage them. This matches the alert source behaviour shipped in 2.24.0. Resources left inconsistent by the bug fixed below, with the teams dropped from state but still assigned on the server, are not corrected automatically: declare the blocks again, apply, then delete them.
- **Upgrade note:** the schedule `default_shift_duration` is now computed as well as optional. Removing it from a configuration no longer resets the schedule to the API default, it keeps whatever the API currently reports; set the duration explicitly to change it.
- **Upgrade note:** the `team` block is now a set on the alert action, call flow, deployment pipeline, escalation policy, event flow, heartbeat monitor, incident template, metric, metric data source, schedule, service, status page and support hour resources, matching the alert source in 2.24.0. Positional access such as `ilert_service.example.team[0].id` fails with `Cannot index a set value`. Use a `for` expression, `one()` or `tolist()` instead. Existing state needs no migration and `dynamic` blocks are unaffected.
- **Upgrade note:** review the first plan after upgrading if you assign teams both in Terraform and in the ilert UI. On a resource that declares at least one `team` block, teams assigned outside Terraform now appear in the plan as a removal, and applying it unassigns them on the server. Previously the read kept only as many teams as the config declared blocks, so extra teams were sometimes invisible — but that was not a safeguard: when the declared team did not sort first by id, the old code churned on every plan and applying it removed the extra team anyway. The behaviour is now consistent and always visible in the plan, matching what the alert source has done since 2.24.0. A resource that declares no `team` block at all is unaffected: its teams stay unmanaged and untouched. This does not hold for the alert action, deployment pipeline, metric and metric data source, whose endpoints replace the teams with an empty list when the field is absent from the payload: on those four, teams assigned outside Terraform are unassigned on the next apply unless the configuration declares them. That is long-standing behaviour, unchanged by this release.
- fix removing every `team` block from a service, heartbeat monitor, escalation policy, support hour, incident template, schedule, status page, event flow or call flow silently doing nothing: the teams were dropped from the Terraform state while remaining assigned on the server, and the apply was reported as successful. The empty list was omitted from the update payload entirely, and the API clears teams on an explicit empty array while treating an omitted field as a no-op. Removing a subset was unaffected. Same bug as the alert source one fixed in 2.24.0 [#159](https://github.com/iLert/terraform-provider-ilert/pull/159)
- add `link_text_template` to the alert source `link_template` block. The API superseded the static `text` display name with a templatable one and no longer returns `text` for link templates that use it, so those link templates read back empty [#157](https://github.com/iLert/terraform-provider-ilert/pull/157)
- deprecate the alert source `link_template` `text` field, it is now optional and kept as a fallback for existing configurations. At least one of `link_text_template` or `text` must be set, this is now validated at plan time instead of failing with an API error during apply [#157](https://github.com/iLert/terraform-provider-ilert/pull/157)
- limit `link_template` to 10 blocks, matching the API [#157](https://github.com/iLert/terraform-provider-ilert/pull/157)
- fix a permanent diff on the deprecated alert source `filter_operator` and `resolve_filter_operator` after an import: the API returns both only when a value was set on the alert source, so an alert source created outside Terraform reads back null while the schema default filled the configuration with `AND`, and every plan reported `+ filter_operator = "AND"` again. The read now falls back to the default when the API stays silent and state holds no value yet, and a value returned by the API still wins [#158](https://github.com/iLert/terraform-provider-ilert/pull/158)
- fix the schedule `default_shift_duration` being dropped from state on import, which reported the duration the API returned as a permanent diff on every plan. The attribute is now computed as well as optional, so a configuration that omits it adopts the API value instead of planning it away [#158](https://github.com/iLert/terraform-provider-ilert/pull/158)
- fix a permanent diff on `team` blocks whose declared order differs from the order the API returns them in, on every resource other than the alert source: the API sorts teams by id, so the ordered `TypeList` produced a plan that swapped ids back and forth on every run and never converged, even directly after a successful apply. Same bug and same fix as [#150](https://github.com/iLert/terraform-provider-ilert/issues/150) shipped for alert sources in 2.24.0. `team` is now a `TypeSet`, and the read binds each configured team `name` to its own team id instead of zipping config and API order by position [#160](https://github.com/iLert/terraform-provider-ilert/pull/160)

## 03.08.2026, Version 2.24.0

- **Upgrade note:** `integration_key` and `integration_url` are now marked sensitive on the heartbeat monitor and deployment pipeline, matching the alert source. An `output` referencing one of them fails with `Output refers to sensitive values` until it is annotated with `sensitive = true`. This redacts console and log output only, the values are still stored in plain text in the Terraform state.
- **Upgrade note:** the alert source `team` block and the team `member` block are now sets, so positional access such as `ilert_team.example.member[0].role` fails with `Cannot index a set value`. Use a `for` expression, `one()` or `tolist()` instead. Existing state needs no migration and `dynamic` blocks are unaffected.
- **Upgrade note:** an alert source's teams are managed by Terraform only once a `team` block is declared, and removing every block now clears them on the server. Alert sources left inconsistent by the bug fixed below, with the teams dropped from state but still assigned on the server, are not corrected automatically: declare the blocks again, apply, then delete them.
- mark `integration_key` and `integration_url` on the deployment pipeline resource as sensitive, so they are redacted from plan, apply and `terraform show` output [#152](https://github.com/iLert/terraform-provider-ilert/pull/152)
- mark `integration_key` and `integration_url` on the heartbeat monitor resource and data source as sensitive [#153](https://github.com/iLert/terraform-provider-ilert/pull/153)
- fix unstable ordering of team `member` blocks on import and refresh; `member` is now a `TypeSet`, so the order the blocks are declared in no longer matters [#154](https://github.com/iLert/terraform-provider-ilert/pull/154)
- fix a permanent diff on alert source `team` blocks whose declared order differs from the order the API returns them in: the API sorts teams by id, so the ordered `TypeList` produced a plan that swapped ids back and forth on every run and never converged, even directly after a successful apply. `team` is now a `TypeSet`, and the read binds each configured team `name` to its own team id instead of zipping config and API order by position [#150](https://github.com/iLert/terraform-provider-ilert/issues/150)
- fix removing every `team` block from an alert source silently doing nothing: the teams were dropped from the Terraform state while remaining assigned on the server. The empty list was omitted from the update payload entirely, and the API only clears teams on an explicit empty array. Removing a subset was unaffected [#151](https://github.com/iLert/terraform-provider-ilert/issues/151)

## 27.07.2026, Version 2.23.1

- fix email address not updating on `EMAIL`/`EMAIL2` alert sources; the computed `integration_key` (holding the previous value from state) was overwriting the new value from the `email` field on update [#148](https://github.com/iLert/terraform-provider-ilert/pull/148)

## 23.07.2026, Version 2.23.0

- add documented `servicenow` (`close_code`, `assignment_group`, `owner_group`, `service`, `service_offering`, `contact_type`) and `autotask` (`note_type`, `note_publish`, `status`) alert action params, service `alias` and call flow `VOICEMAIL` `disable_transcription` [#146](https://github.com/iLert/terraform-provider-ilert/pull/146)
- add `VIEWER` to the user resource role and the team member role [#146](https://github.com/iLert/terraform-provider-ilert/pull/146)
- fix reading autotask alert actions and connections whose `queue_id`/`company_id` the API returns as strings [#146](https://github.com/iLert/terraform-provider-ilert/pull/146)

## 16.06.2026, Version 2.22.1

- raise `not_resolved_delay_sec` upper bound on the alert action resource from 7200 to 172800 (2 days) to match the iLert API/UI [#145](https://github.com/iLert/terraform-provider-ilert/pull/145)

## 09.06.2026, Version 2.22.0

- fix spurious filter_operator/resolve_filter_operator diff on non-email alert sources [#135](https://github.com/iLert/terraform-provider-ilert/pull/135)
- add `severity_template` (dynamic severity mapping) and `severity` (default severity) to the alert source resource in [#140](https://github.com/iLert/terraform-provider-ilert/pull/140)
- mark Terraform-created alert sources as setup finished in [#141](https://github.com/iLert/terraform-provider-ilert/pull/141)
- add `services` (default services), `services_template` (dynamic services mapping) and `auto_create_services` to alert source resource [#142](https://github.com/iLert/terraform-provider-ilert/pull/142)
- add `accept_alert_on_answer` to call flow `CREATE_ALERT` node metadata [#143](https://github.com/iLert/terraform-provider-ilert/pull/143)

## 05.06.2026, Version 2.21.0

- bump `ilert-go` with improved API error transparency: non-JSON error responses now report status, server, request-id and a body snippet, transport failures are classified (timeout / DNS / TLS / connection), and transient intermediary (WAF/proxy) blocks are retried while genuine client errors fail fast [#138](https://github.com/iLert/terraform-provider-ilert/pull/138)
- add `debug` provider argument (and `ILERT_DEBUG` environment variable) to enable full request/response tracing [#138](https://github.com/iLert/terraform-provider-ilert/pull/138)
- feature/alert-action-alert-source-relation in [#136](https://github.com/iLert/terraform-provider-ilert/pull/136)
- feature/event-flow-integration in [#139](https://github.com/iLert/terraform-provider-ilert/pull/139)

## 22.04.2026, Version 2.20.0

- feature/alert-action-reroute in [#133](https://github.com/iLert/terraform-provider-ilert/pull/133)

## 23.03.2026, Version 2.19.2

- fix on deprecated theme mode field in status page resource

## 19.03.2026, Version 2.19.1

- feature/status-page_groups-registry in [#131](https://github.com/iLert/terraform-provider-ilert/pull/131)
- benjaminguttmann-avtq/website-add-call-flow-node-type-parallel-route-call in [#130](https://github.com/iLert/terraform-provider-ilert/pull/130)

## 13.03.2026, Version 2.19.0

- feature/teams-escalation-rule in [#129](https://github.com/iLert/terraform-provider-ilert/pull/129)
- feature/custom-http-headers-webhook-alert-action in [#128](https://github.com/iLert/terraform-provider-ilert/pull/128)

## 11.03.2026, Version 2.18.0

- feature/event-flows in [#127](https://github.com/iLert/terraform-provider-ilert/pull/127)

## 06.03.2026, Version 2.17.0

- feature/support-hour-exceptions in [#126](https://github.com/iLert/terraform-provider-ilert/pull/126)

## 03.03.2026, Version 2.16.5

- fix/resource-ordering in [#125](https://github.com/iLert/terraform-provider-ilert/pull/125)

## 02.03.2026, Version 2.16.4

- fix/call-flow-node-validation in [#124](https://github.com/iLert/terraform-provider-ilert/pull/124)

## 27.02.2026, Version 2.16.3

- bug/fix-out-of-range-index in [#123](https://github.com/iLert/terraform-provider-ilert/pull/123)

## 24.02.2026, Version 2.16.2

- fix/cross-cutting in [#121](https://github.com/iLert/terraform-provider-ilert/pull/121)

## 13.02.2026, Version 2.16.1

- fix regression in alert action resource

## 13.02.2026, Version 2.16.0

- feature/resource-registry-expansion in [#118](https://github.com/iLert/terraform-provider-ilert/pull/118)

## 09.02.2026, Version 2.15.1

- maintenance release:
   - added v2 for go package
   - upgraded Go to 1.23
   - modernise code

## 06.02.2026, Version 2.15.0

- feature/resource-registry in [#117](https://github.com/iLert/terraform-provider-ilert/pull/117)

## 02.02.2026, Version 2.14.5

- benjaminguttmann-avtq/fix-schedule-docs-typo in [#114](https://github.com/iLert/terraform-provider-ilert/pull/114)
- benjaminguttmann-avtq/docs-escalation-policy-properties-errors in [#115](https://github.com/iLert/terraform-provider-ilert/pull/115)
- fix/integration-type-restrictions in [#116](https://github.com/iLert/terraform-provider-ilert/pull/116)

## 06.01.2026, Version 2.14.4

- fix/heartbeat2-integration-type in [#113](https://github.com/iLert/terraform-provider-ilert/pull/113)

## 21.10.2025, Version 2.14.3

- fix/heartbeats in [#111](https://github.com/iLert/terraform-provider-ilert/pull/111)

## 17.09.2025, Version 2.14.2

- fix/order-team-members in [#108](https://github.com/iLert/terraform-provider-ilert/pull/108)

## 16.09.2025, Version 2.14.1

- fix/team-members-order in [#107](https://github.com/iLert/terraform-provider-ilert/pull/107)

## 03.09.2025, Version 2.14.0

- feature/add-new-integration-types in [#106](https://github.com/iLert/terraform-provider-ilert/pull/106)

## 11.08.2025, Version 2.13.0

- feature/call-flows in [#104](https://github.com/iLert/terraform-provider-ilert/pull/104)

## 06.06.2025, Version 2.12.1

- feature/heartbeat-monitor-datasource-fields in [#103](https://github.com/iLert/terraform-provider-ilert/pull/103)

## 28.04.2025, Version 2.12.0

- feature/heartbeat-monitors_new-alert-source-fields in [#102](https://github.com/iLert/terraform-provider-ilert/pull/102)

## 08.04.2025, Version 2.11.2

- fix/incident-template-send-notification in [#101](https://github.com/iLert/terraform-provider-ilert/pull/101)

## 29.11.2024, Version 2.11.1

- feature/deployment-pipeline-gitlab in [#97](https://github.com/iLert/terraform-provider-ilert/pull/97)

## 17.11.2024, Version 2.11.0

- feature/deployment-pipeline in [#96](https://github.com/iLert/terraform-provider-ilert/pull/96)

## 01.10.2024, Version 2.10.0

- feature/alert-action-conditions-field in [#94](https://github.com/iLert/terraform-provider-ilert/pull/94)

## 16.09.2024, Version 2.9.1

- feature/additional-body-template-fields in [#93](https://github.com/iLert/terraform-provider-ilert/pull/93)

## 22.08.2024, Version 2.9.0

- feature/new-api-resources pt.1 in [#92](https://github.com/iLert/terraform-provider-ilert/pull/92)

## 24.07.2024, Version 2.8.6

- fix/microsoft-teams-webhook-validation [#90](https://github.com/iLert/terraform-provider-ilert/pull/90)

## 19.07.2024, Version 2.8.5

- Add microsoft_teams_webhook to alert actions [#89](https://github.com/iLert/terraform-provider-ilert/pull/89)

## 09.07.2024, Version 2.8.4

- Add region to user [#88](https://github.com/iLert/terraform-provider-ilert/pull/88)

## 03.07.2024, Version 2.8.0

- Add send no invitation option to user resource in [#87](https://github.com/iLert/terraform-provider-ilert/pull/87)

## 06.05.2024, Version 2.7.1

- fix/teams-alert-action-connector in [#86](https://github.com/iLert/terraform-provider-ilert/pull/86)

## 25.04.2024, Version 2.7.0

- feature/alert-actions-connectors-v2 in [#85](https://github.com/iLert/terraform-provider-ilert/pull/85)

## 20.02.2024, Version 2.6.1

- fix/alert-actions-teams in [#84](https://github.com/iLert/terraform-provider-ilert/pull/84)
   - ensures existing scripts using one alert source with no team explicitly set to use legacy api without breaking

## 01.02.2024, Version 2.6.0

- we dont recommend using this version if you are managing alert actions, please upgrade to at least v2.6.1
- feature/alert-actions-v2 in [#60](https://github.com/iLert/terraform-provider-ilert/pull/60)

## 30.01.2024, Version 2.5.1

- fix/alert-source-support-hours-response in [#82](https://github.com/iLert/terraform-provider-ilert/pull/82)

## 12.01.2024, Version 2.5.0

- feature/add-telegram-alert-action-type in [#80](https://github.com/iLert/terraform-provider-ilert/pull/80)

## 05.01.2024, Version 2.4.1

- fix/status-page-theme-mode-field in [#79](https://github.com/iLert/terraform-provider-ilert/pull/79)

## 03.01.2024, Version 2.4.0

- fix/deprecate-uptime-monitors in [#74](https://github.com/iLert/terraform-provider-ilert/pull/74)
- feature/support-hours-resource in [#77](https://github.com/iLert/terraform-provider-ilert/pull/77)
   - fixes issue [#76](https://github.com/iLert/terraform-provider-ilert/issues/76)
- feature/status-page-layout-fields in [#78](https://github.com/iLert/terraform-provider-ilert/pull/78)

## 15.12.2023, Version 2.3.1

- fix/alert-action-delay-sec-restrictions in [#75](https://github.com/iLert/terraform-provider-ilert/pull/75)

## 12.12.2023, Version 2.3.0

- feature/improve-error-logging in [#71](https://github.com/iLert/terraform-provider-ilert/pull/71)
- feature/alert-source-link-priority-templates in [#73](https://github.com/iLert/terraform-provider-ilert/pull/73)

## 27.11.2023, Version 2.2.1

- fix/alert-action-delay-sec-validation in [#65](https://github.com/iLert/terraform-provider-ilert/pull/65)

## 13.11.2023, Version 2.2.0

- feature/alert-action-new-trigger-type-delaysec in [#63](https://github.com/iLert/terraform-provider-ilert/pull/63)

## 23.10.2023, Version 2.1.1

- fix/user-preferences-optional-contact in [#61](https://github.com/iLert/terraform-provider-ilert/pull/61)

## 09.10.2023, Version 2.1.0

- feature/escalation-policy-new-fields in [#57](https://github.com/iLert/terraform-provider-ilert/pull/57)
- feature/alert-source-new-fields in [#58](https://github.com/iLert/terraform-provider-ilert/pull/58)
- feature/alert-action-new-fields in [#59](https://github.com/iLert/terraform-provider-ilert/pull/59)

## 29.09.2023, Version 2.0.4

- fix/alert-action-jira-types in [#55](https://github.com/iLert/terraform-provider-ilert/pull/55)

## 02.05.2023, Version 2.0.3

- fix/status-page-missing-field-1 in [#53](https://github.com/iLert/terraform-provider-ilert/pull/53)

## 10.03.2023, Version 2.0.2

- update goreleaser in [#52](https://github.com/iLert/terraform-provider-ilert/pull/52)

## 10.03.2023, Version 2.0.1

- fix/go release 1.19 in [#51](https://github.com/iLert/terraform-provider-ilert/pull/51)

## 08.03.2023, Version 2.0.0 - API user preference migration: see [migration changes](https://docs.ilert.com/rest-api/api-version-history/api-user-preference-migration-2023#migrating-ilert-go-and-or-terraform) for a detailed migration guide

- feature/notification settings 2.0 in [#50](https://github.com/iLert/terraform-provider-ilert/pull/50)
   - remove notification settings from user resource
   - add user contacts
      - email
      - phone number
   - add user notification preferences
      - alert (alert creation)
      - duty (on-call)
      - subscription (subscriber to incident, service, status page)
      - update (alert update changes)
   - update all examples, add additional readme's
   - documentation overhaul

## 03.03.2023, Version 1.11.4

- fix/status-page-missing-field in [#49](https://github.com/iLert/terraform-provider-ilert/pull/49)
   - addresses issue [#48](https://github.com/iLert/terraform-provider-ilert/issues/48)

## 20.02.2023, Version 1.11.3

- fix/remove-deprecated-schema in [#46](https://github.com/iLert/terraform-provider-ilert/pull/46)
   - addresses issue [#45](https://github.com/iLert/terraform-provider-ilert/issues/45)

## 08.02.2023, Version 1.11.2

- fix/optional-username in [#44](https://github.com/iLert/terraform-provider-ilert/pull/44)

## 08.02.2023, Version 1.11.1

- fix/resource-schema-validation in [#43](https://github.com/iLert/terraform-provider-ilert/pull/43)
   - add nil checks to validation methods

## 18.01.2023, Version 1.11.0

- feature/metrics in [#42](https://github.com/iLert/terraform-provider-ilert/pull/42)
   - add metrics resource and data source
   - add metric data sources resource and data source

## 12.01.2023, Version 1.10.0

- fix/update-changelog-12_22 in [#39](https://github.com/iLert/terraform-provider-ilert/pull/39)
- fix/update-docs-deprecated-fields in [#40](https://github.com/iLert/terraform-provider-ilert/pull/40)
- feature/status-page-groups [#41](https://github.com/iLert/terraform-provider-ilert/pull/41)

## 28.11.2022, Version 1.9.1

- fix/alert action docs alert filter in [#38](https://github.com/iLert/terraform-provider-ilert/pull/38)

## 28.11.2022, Version 1.9.0

- fix/improve data source error messages in [#33](https://github.com/iLert/terraform-provider-ilert/pull/33)
- fix/alert action docs & iLert to ilert in [#34](https://github.com/iLert/terraform-provider-ilert/pull/34)
- feature/add alert filter field to alert action in [#35](https://github.com/iLert/terraform-provider-ilert/pull/35)
- feature/move automation rule status page ip filter in [#36](https://github.com/iLert/terraform-provider-ilert/pull/36)
- fix/add docu for automation rule type in [#37](https://github.com/iLert/terraform-provider-ilert/pull/37)

## 08.09.2022, Version 1.8.0

- add support for multiple responders in escalation rule (escalation policy)

## 07.09.2022, Version 1.7.3

- fix incident template + example
- fix schedule + example

## 05.09.2022, Version 1.7.2

- improve data source search for:
   - alert actions
   - alert sources
   - connectors
   - escalation policies
   - incident templates
   - schedules
   - services
   - status pages
   - teams
   - uptime monitors
   - users

## 01.09.2022, Version 1.7.1

- upgrade to go 1.19

## 01.09.2022, Version 1.7.0

- add schedule data source and resource
- fix issue that changes still happen if same resource is applied multiple times
   - fix service
   - fix status page
   - fix uptime monitor
   - fix user
   - fix team
- remove unnecessary field activated on statuspage

## 24.08.2022, Version 1.6.4

- fix [#22](https://github.com/iLert/terraform-provider-ilert/issues/22)

## 09.08.2022, Version 1.6.3

- fix parameter error send_notification on automation rules

## 28.07.2022, Version 1.6.2

- fix 429 error code problem if a lot of resources are applied

## 27.07.2022, Version 1.6.1

- fix [#19](https://github.com/iLert/terraform-provider-ilert/issues/19)

## 14.07.2022, Version 1.6.0 - API Version Update

### version renaming changes, see: https://docs.ilert.com/rest-api/api-version-history

- add alert action data source and resource
- add service data source and resource
- add status page data source and resource
- add incident template data source and resource
- add automation rule resource
- deprecate connection data source and resource
- deprecate some legacy fields in resources

## 16.04.2022, Version 1.5.1

- fix connection resource trigger_types validation
- fix connection resource trigger_types docs
- fix email subject param in the connection resource
- fix user resource mobile and landline blocks
- fix all resources exists checks

## 14.04.2022, Version 1.5.0

- add timeout context to all resources
- replace custom validation functions
- minor bug fixes

## 19.01.2022, Version 1.4.5

- upgrade dependencies for github actions

## 19.01.2022, Version 1.4.4

- upgrade dependencies

## 18.01.2022, Version 1.4.3

- fix github actions

## 18.01.2022, Version 1.4.2

- fix ssl uptime monitor updates

## 18.01.2022, Version 1.4.1

- fix uptime monitor creation crash

## 18.01.2022, Version 1.4.0

- add more uptime monitor check params
- add new uptime monitor type: ssl

## 14.04.2021, Version 1.3.1

- add auto raise incidents prop to support hours

## 09.04.2021, Version 1.3.0

- add new alert source types
- add new connection types
- add new connector types

## 12.03.2021, Version 1.2.0

- add team data source and resource

## 16.11.2020, Version 1.1.3

- fix user language case

## 9.11.2020, Version 1.1.2

- add integration url to alert source data source and resource

## 8.11.2020, Version 1.1.1

- add jira alert source type

## 6.11.2020, Version 1.1.0

- add connection data source and resource
- add connector data source and resource
- remove type argument from escalation rule
- user standard user agent header for each request

## 22.10.2020, Version 1.0.0

- add alert source data source and resource
- add escalation policy data source and resource
- add schedule data source and resource
- add user data source and resource
- add uptime monitor data source and resource
