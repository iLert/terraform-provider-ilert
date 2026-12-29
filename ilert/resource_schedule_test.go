package ilert

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/iLert/ilert-go/v4"
)

func TestFlattenRestrictionListSorted_UsesConfigOrder(t *testing.T) {
	serverRestrictions := []ilert.LayerRestriction{
		newLayerRestriction("THURSDAY", "07:00", "THURSDAY", "18:00"),
		newLayerRestriction("MONDAY", "07:00", "MONDAY", "18:00"),
		newLayerRestriction("TUESDAY", "07:00", "TUESDAY", "18:00"),
	}

	configRestrictions := []any{
		newRestrictionConfig("MONDAY", "07:00", "MONDAY", "18:00"),
		newRestrictionConfig("TUESDAY", "07:00", "TUESDAY", "18:00"),
		newRestrictionConfig("THURSDAY", "07:00", "THURSDAY", "18:00"),
	}

	got, err := flattenRestrictionListSorted(serverRestrictions, configRestrictions)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	gotOrder := restrictionFromDayOrder(got)
	wantOrder := []string{"MONDAY", "TUESDAY", "THURSDAY"}
	if !reflect.DeepEqual(gotOrder, wantOrder) {
		t.Fatalf("expected order %v, got %v", wantOrder, gotOrder)
	}
}

func TestFlattenRestrictionListSorted_AppendsUnmatchedServerRestrictions(t *testing.T) {
	serverRestrictions := []ilert.LayerRestriction{
		newLayerRestriction("WEDNESDAY", "07:00", "WEDNESDAY", "18:00"),
		newLayerRestriction("MONDAY", "07:00", "MONDAY", "18:00"),
		newLayerRestriction("FRIDAY", "07:00", "FRIDAY", "18:00"),
	}

	configRestrictions := []any{
		newRestrictionConfig("MONDAY", "07:00", "MONDAY", "18:00"),
		newRestrictionConfig("TUESDAY", "07:00", "TUESDAY", "18:00"),
	}

	got, err := flattenRestrictionListSorted(serverRestrictions, configRestrictions)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	gotOrder := restrictionFromDayOrder(got)
	wantOrder := []string{"MONDAY", "WEDNESDAY", "FRIDAY"}
	if !reflect.DeepEqual(gotOrder, wantOrder) {
		t.Fatalf("expected order %v, got %v", wantOrder, gotOrder)
	}
}

func TestFlattenRestrictionListSorted_SkipsInvalidRestrictionEntries(t *testing.T) {
	validFrom := ilert.TimeOfWeek{DayOfWeek: "MONDAY", Time: "07:00"}
	serverRestrictions := []ilert.LayerRestriction{
		{
			From: &validFrom,
			To:   nil,
		},
		newLayerRestriction("TUESDAY", "07:00", "TUESDAY", "18:00"),
	}

	configRestrictions := []any{
		newRestrictionConfig("MONDAY", "07:00", "MONDAY", "18:00"),
		newRestrictionConfig("TUESDAY", "07:00", "TUESDAY", "18:00"),
	}

	got, err := flattenRestrictionListSorted(serverRestrictions, configRestrictions)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	gotOrder := restrictionFromDayOrder(got)
	wantOrder := []string{"TUESDAY"}
	if !reflect.DeepEqual(gotOrder, wantOrder) {
		t.Fatalf("expected order %v, got %v", wantOrder, gotOrder)
	}
}

func TestTransformScheduleResource_KeepsDefaultShiftDurationOnImport(t *testing.T) {
	// On import there is no configuration to read the duration back from. Dropping it
	// left the attribute null in state, so an exported configuration naming the duration
	// the API reported read as a permanent diff on every plan after the import.
	d := schema.TestResourceDataRaw(t, resourceSchedule().Schema, map[string]any{})

	schedule := &ilert.Schedule{
		Name:                 "test-schedule",
		Type:                 ilert.ScheduleType.Static,
		Timezone:             "Europe/Berlin",
		DefaultShiftDuration: "PT8H",
	}

	if err := transformScheduleResource(schedule, d); err != nil {
		t.Fatalf("unexpected error transforming schedule: %v", err)
	}

	if got := d.Get("default_shift_duration").(string); got != "PT8H" {
		t.Fatalf("expected default_shift_duration to be \"PT8H\", got %q", got)
	}
}

func TestTransformScheduleResource_DefaultShiftDurationFollowsTheAPI(t *testing.T) {
	// A configured duration must not survive a change made outside of Terraform, otherwise
	// the drift never shows up in the plan.
	d := schema.TestResourceDataRaw(t, resourceSchedule().Schema, map[string]any{
		"name":                   "test-schedule",
		"type":                   ilert.ScheduleType.Static,
		"timezone":               "Europe/Berlin",
		"default_shift_duration": "PT8H",
	})

	schedule := &ilert.Schedule{
		Name:                 "test-schedule",
		Type:                 ilert.ScheduleType.Static,
		Timezone:             "Europe/Berlin",
		DefaultShiftDuration: "PT24H",
	}

	if err := transformScheduleResource(schedule, d); err != nil {
		t.Fatalf("unexpected error transforming schedule: %v", err)
	}

	if got := d.Get("default_shift_duration").(string); got != "PT24H" {
		t.Fatalf("expected default_shift_duration to follow the API and be \"PT24H\", got %q", got)
	}
}

const layerDateFormat = "2006-01-02T15:04"

// layerDate is the local time in the timezone, offset from now, the way the API writes it.
func layerDate(t *testing.T, timezone string, offset time.Duration) string {
	t.Helper()
	location, err := time.LoadLocation(timezone)
	if err != nil {
		t.Fatalf("unexpected error loading %s: %v", timezone, err)
	}
	return time.Now().In(location).Add(offset).Format(layerDateFormat)
}

// fakeScheduleAPI holds schedule 1 and treats its layers like the API does: it replaces
// all of them when the list it is sent differs from the running ones and keeps them when
// it is sent none, cuts dates to the minute, moves an end date in the past to now, and
// returns only the layers that have not ended.
type fakeScheduleAPI struct {
	t        *testing.T
	client   *ilert.Client
	schedule ilert.Schedule
	bodies   []string // of the writes
	created  []string // the names of the layers the writes created
}

func newFakeScheduleAPI(t *testing.T, timezone string, layers ...ilert.ScheduleLayer) *fakeScheduleAPI {
	t.Helper()
	api := &fakeScheduleAPI{t: t, schedule: ilert.Schedule{
		ID: 1, Name: "test-schedule", Timezone: timezone, Type: ilert.ScheduleType.Recurring,
		ScheduleLayers: layers, Teams: []ilert.TeamShort{},
	}}
	server := httptest.NewServer(http.HandlerFunc(api.serve))
	t.Cleanup(server.Close)
	api.client = ilert.NewClient(ilert.WithAPIEndpoint(server.URL), ilert.WithAPIToken("test"))
	return api
}

func (api *fakeScheduleAPI) serve(w http.ResponseWriter, r *http.Request) {
	status := http.StatusOK
	switch r.Method + " " + r.URL.Path {
	case "GET /api/schedules/1":
	case "POST /api/schedules":
		status = http.StatusCreated
		api.write(r)
	case "PUT /api/schedules/1":
		api.write(r)
	default:
		api.t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		status = http.StatusNotFound
	}

	response := struct {
		ilert.Schedule
		ScheduleLayers []ilert.ScheduleLayer `json:"scheduleLayers"`
	}{api.schedule, api.running()}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(response)
}

func (api *fakeScheduleAPI) write(r *http.Request) {
	var raw json.RawMessage
	var sent ilert.Schedule
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		api.t.Errorf("unexpected body: %v", err)
	}
	if err := json.Unmarshal(raw, &sent); err != nil {
		api.t.Errorf("unexpected body: %v", err)
	}
	api.bodies = append(api.bodies, string(raw))
	if r.Method == http.MethodPost && len(sent.ScheduleLayers) == 0 {
		api.t.Error("the API rejects a new recurring schedule without layers")
	}

	layers := api.running()
	api.schedule.Name, api.schedule.Timezone = sent.Name, sent.Timezone
	if sent.ScheduleLayers == nil {
		return
	}
	for i := range sent.ScheduleLayers {
		layer := &sent.ScheduleLayers[i]
		layer.StartsOn = layer.StartsOn[:len(layerDateFormat)]
		if layer.EndsOn != "" {
			layer.EndsOn = layer.EndsOn[:len(layerDateFormat)]
		}
	}
	if reflect.DeepEqual(layers, sent.ScheduleLayers) {
		return
	}
	now := layerDate(api.t, api.schedule.Timezone, 0)
	for i := range sent.ScheduleLayers {
		layer := &sent.ScheduleLayers[i]
		if layer.EndsOn != "" && layer.EndsOn < now {
			layer.EndsOn = now
		}
		api.created = append(api.created, layer.Name)
	}
	api.schedule.ScheduleLayers = sent.ScheduleLayers
}

func (api *fakeScheduleAPI) running() []ilert.ScheduleLayer {
	now := layerDate(api.t, api.schedule.Timezone, 0)
	running := make([]ilert.ScheduleLayer, 0)
	for _, layer := range api.schedule.ScheduleLayers {
		if layer.EndsOn == "" || layer.EndsOn > now {
			running = append(running, layer)
		}
	}
	return running
}

func newScheduleLayer(name, endsOn string) ilert.ScheduleLayer {
	return ilert.ScheduleLayer{
		Name: name, StartsOn: "2026-01-05T09:00", EndsOn: endsOn, Rotation: "P7D", Users: []ilert.User{{ID: 1}},
	}
}

func newScheduleLayerConfig(name, endsOn string) map[string]any {
	layer := map[string]any{
		"name": name, "starts_on": "2026-01-05T09:00", "rotation": "P7D", "user": []any{map[string]any{"id": "1"}},
	}
	if endsOn != "" {
		layer["ends_on"] = endsOn
	}
	return layer
}

func newScheduleConfig(timezone string, layers ...any) map[string]any {
	return map[string]any{
		"name": "test-schedule", "timezone": timezone, "type": ilert.ScheduleType.Recurring, "schedule_layer": layers,
	}
}

// scheduleState is the state of schedule 1 after an apply of the configuration.
func scheduleState(t *testing.T, config map[string]any) *terraform.InstanceState {
	t.Helper()
	d := schema.TestResourceDataRaw(t, resourceSchedule().Schema, config)
	d.SetId("1")
	return d.State()
}

// plan refreshes the state and returns it with the attributes the plan changes.
func (api *fakeScheduleAPI) plan(state *terraform.InstanceState, config map[string]any) (*terraform.InstanceState, *terraform.InstanceDiff, []string) {
	api.t.Helper()
	if state != nil {
		refreshed, diags := resourceSchedule().RefreshWithoutUpgrade(context.Background(), state, api.client)
		if diags.HasError() {
			api.t.Fatalf("unexpected error refreshing: %v", diags)
		}
		state = refreshed
	}
	diff, err := resourceSchedule().Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), api.client)
	if err != nil {
		api.t.Fatalf("unexpected error planning: %v", err)
	}
	changes := make([]string, 0)
	if diff != nil {
		for key, attr := range diff.Attributes {
			if attr.Old != attr.New || attr.NewRemoved {
				changes = append(changes, key+": "+attr.Old+" => "+attr.New)
			}
		}
	}
	slices.Sort(changes)
	return state, diff, changes
}

// apply plans and applies the configuration and expects the plan after it to be empty.
func (api *fakeScheduleAPI) apply(state *terraform.InstanceState, config map[string]any) *terraform.InstanceState {
	api.t.Helper()
	state, diff, changes := api.plan(state, config)
	if len(changes) == 0 {
		api.t.Fatal("expected the plan to show changes")
	}
	state, diags := resourceSchedule().Apply(context.Background(), state, diff, api.client)
	if diags.HasError() {
		api.t.Fatalf("unexpected error applying: %v", diags)
	}
	return api.expectEmptyPlan(state, config)
}

func (api *fakeScheduleAPI) expectEmptyPlan(state *terraform.InstanceState, config map[string]any) *terraform.InstanceState {
	api.t.Helper()
	state, _, changes := api.plan(state, config)
	if len(changes) > 0 {
		api.t.Errorf("expected an empty plan, got:\n%s", strings.Join(changes, "\n"))
	}
	return state
}

func (api *fakeScheduleAPI) expectRunning(want ...string) {
	api.t.Helper()
	got := make([]string, 0)
	for _, layer := range api.running() {
		got = append(got, strings.TrimSpace(layer.Name+" "+layer.EndsOn))
	}
	if !slices.Equal(got, want) {
		api.t.Errorf("expected the running layers %q, got %q", want, got)
	}
}

func TestScheduleLayerEndsOn_SetChangeRemove(t *testing.T) {
	api := newFakeScheduleAPI(t, "Europe/Berlin")
	first, second := layerDate(t, "Europe/Berlin", 48*time.Hour), layerDate(t, "Europe/Berlin", 96*time.Hour)

	state := api.apply(nil, newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", first)))
	api.expectRunning("a " + first)

	state = api.apply(state, newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", second)))
	api.expectRunning("a " + second)

	state = api.apply(state, newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", "")))
	api.expectRunning("a")

	api.apply(state, newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", first)))
	api.expectRunning("a " + first)
}

func TestScheduleLayerEndsOn_IgnoresSeconds(t *testing.T) {
	api := newFakeScheduleAPI(t, "Europe/Berlin")
	date := layerDate(t, "Europe/Berlin", 48*time.Hour)
	api.apply(nil, newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", date+":00")))

	for state, configs := range map[string][]string{
		date:         {date, date + ":00", date + ":00.000", date + ":30"},
		date + ":00": {date, date + ":00"},
	} {
		for _, config := range configs {
			api.expectEmptyPlan(
				scheduleState(t, newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", state))),
				newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", config)))
		}
	}

	_, _, changes := api.plan(
		scheduleState(t, newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", date))),
		newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", layerDate(t, "Europe/Berlin", 49*time.Hour))))
	if len(changes) != 1 || !strings.HasPrefix(changes[0], "schedule_layer.0.ends_on: "+date) {
		t.Errorf("expected only ends_on to change, got %q", changes)
	}
}

func TestScheduleLayerEndsOn_KeepsEndedLayers(t *testing.T) {
	past := layerDate(t, "Europe/Berlin", -48*time.Hour)
	cases := []struct {
		name   string
		layers []any
	}{
		{"only layer", []any{newScheduleLayerConfig("a", past)}},
		{"first of two", []any{newScheduleLayerConfig("a", past), newScheduleLayerConfig("b", "")}},
		{"last of two", []any{newScheduleLayerConfig("b", ""), newScheduleLayerConfig("a", past)}},
		{"between two", []any{newScheduleLayerConfig("b", ""), newScheduleLayerConfig("a", past), newScheduleLayerConfig("c", "")}},
		{"two in a row", []any{newScheduleLayerConfig("a", past), newScheduleLayerConfig("d", past+":00"), newScheduleLayerConfig("b", "")}},
		{"same name as the running one", []any{newScheduleLayerConfig("b", past), newScheduleLayerConfig("b", "")}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			running := make([]ilert.ScheduleLayer, 0)
			names := make([]string, 0)
			for _, layer := range tc.layers {
				if layer := layer.(map[string]any); layer["ends_on"] == nil {
					running = append(running, newScheduleLayer(layer["name"].(string), ""))
					names = append(names, layer["name"].(string))
				}
			}
			api := newFakeScheduleAPI(t, "Europe/Berlin", running...)
			config := newScheduleConfig("Europe/Berlin", tc.layers...)
			state := api.expectEmptyPlan(scheduleState(t, config), config)

			// a change elsewhere must not create the ended layer again, or touch the running ones
			config["name"] = "renamed"
			api.apply(state, config)
			if len(api.created) > 0 {
				t.Errorf("expected no layer to be created, got %q", api.created)
			}
			api.expectRunning(names...)
		})
	}
}

func TestScheduleLayerEndsOn_ChangesTheRunningLayerBesideAnEndedOne(t *testing.T) {
	past := layerDate(t, "Europe/Berlin", -48*time.Hour)
	api := newFakeScheduleAPI(t, "Europe/Berlin", newScheduleLayer("b", ""))
	state := scheduleState(t, newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", past), newScheduleLayerConfig("b", "")))

	running := newScheduleLayerConfig("b", "")
	running["rotation"] = "P1D"
	config := newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", past), running)
	_, _, changes := api.plan(state, config)
	if want := []string{"schedule_layer.1.rotation: P7D => P1D"}; !slices.Equal(changes, want) {
		t.Errorf("expected the changes %q, got %q", want, changes)
	}

	api.apply(state, config)
	if !slices.Equal(api.created, []string{"b"}) {
		t.Errorf("expected only the running layer to be written, got %q", api.created)
	}
}

func TestScheduleLayerEndsOn_UsesTheTimezoneOfTheSchedule(t *testing.T) {
	// The local times of these two are 25 hours apart, so the current time in UTC has passed
	// in the first and is still ahead in the second.
	now := time.Now().UTC().Format(layerDateFormat)

	ended := newFakeScheduleAPI(t, "Pacific/Kiritimati", newScheduleLayer("b", ""))
	config := newScheduleConfig("Pacific/Kiritimati", newScheduleLayerConfig("a", now), newScheduleLayerConfig("b", ""))
	ended.expectEmptyPlan(scheduleState(t, config), config)

	// the API no longer has layer a, though it has not ended: it was removed there
	removed := newFakeScheduleAPI(t, "Pacific/Pago_Pago", newScheduleLayer("b", ""))
	config = newScheduleConfig("Pacific/Pago_Pago", newScheduleLayerConfig("a", now), newScheduleLayerConfig("b", ""))
	removed.apply(scheduleState(t, config), config)
	removed.expectRunning("a "+now, "b")
}

func TestScheduleLayerEndsOn_KeepsAnEndedLayerInAnOffsetTimezone(t *testing.T) {
	// The API takes offsets as a timezone, which Go does not know by name.
	d := schema.TestResourceDataRaw(t, resourceSchedule().Schema, newScheduleConfig("+02:00",
		newScheduleLayerConfig("a", layerDate(t, "UTC", -48*time.Hour)),
		newScheduleLayerConfig("b", layerDate(t, "UTC", time.Hour))))
	d.SetId("1")

	if err := transformScheduleResource(&ilert.Schedule{
		Name: "test-schedule", Timezone: "+02:00", Type: ilert.ScheduleType.Recurring, ScheduleLayers: []ilert.ScheduleLayer{},
	}, d); err != nil {
		t.Fatalf("unexpected error transforming schedule: %v", err)
	}
	if got := d.Get("schedule_layer.#").(int); got != 1 || d.Get("schedule_layer.0.name") != "a" {
		t.Errorf("expected only the ended layer to be kept, got %v", d.Get("schedule_layer"))
	}
}

func TestScheduleLayerEndsOn_EndsALayerWithADateInThePast(t *testing.T) {
	past := layerDate(t, "Europe/Berlin", -48*time.Hour)

	t.Run("beside a running layer", func(t *testing.T) {
		api := newFakeScheduleAPI(t, "Europe/Berlin", newScheduleLayer("a", ""), newScheduleLayer("b", ""))
		state := scheduleState(t, newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", ""), newScheduleLayerConfig("b", "")))
		api.apply(state, newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", past), newScheduleLayerConfig("b", "")))
		api.expectRunning("b")
	})

	// The client leaves out an empty list of layers, and the API keeps its layers then.
	t.Run("as the last running layer", func(t *testing.T) {
		api := newFakeScheduleAPI(t, "Europe/Berlin", newScheduleLayer("a", ""))
		state := scheduleState(t, newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", "")))
		api.apply(state, newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", past)))
		api.expectRunning()
	})

	t.Run("on create", func(t *testing.T) {
		api := newFakeScheduleAPI(t, "Europe/Berlin")
		api.apply(nil, newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", past)))
		api.expectRunning()
	})
}

func TestScheduleLayerEndsOn_ReopensAnEndedLayer(t *testing.T) {
	past, future := layerDate(t, "Europe/Berlin", -48*time.Hour), layerDate(t, "Europe/Berlin", 48*time.Hour)
	for _, endsOn := range []string{future, ""} {
		api := newFakeScheduleAPI(t, "Europe/Berlin", newScheduleLayer("b", ""))
		state := scheduleState(t, newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", past), newScheduleLayerConfig("b", "")))
		api.apply(state, newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", endsOn), newScheduleLayerConfig("b", "")))
		api.expectRunning(strings.TrimSpace("a "+endsOn), "b")
	}
}

func TestScheduleLayerEndsOn_ShowsADateSetOutsideOfTerraform(t *testing.T) {
	future := layerDate(t, "Europe/Berlin", 48*time.Hour)
	api := newFakeScheduleAPI(t, "Europe/Berlin", newScheduleLayer("a", future))
	config := newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", ""))

	state, _, changes := api.plan(scheduleState(t, config), config)
	if want := []string{"schedule_layer.0.ends_on: " + future + " => "}; !slices.Equal(changes, want) {
		t.Fatalf("expected the plan to remove the date, %q, got %q", want, changes)
	}
	api.apply(state, config)
	api.expectRunning("a")
}

func TestScheduleLayerEndsOn_ShowsAnEndedLayerExtendedOutsideOfTerraform(t *testing.T) {
	past, future := layerDate(t, "Europe/Berlin", -48*time.Hour), layerDate(t, "Europe/Berlin", 48*time.Hour)
	api := newFakeScheduleAPI(t, "Europe/Berlin", newScheduleLayer("a", future), newScheduleLayer("b", ""))
	config := newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", past), newScheduleLayerConfig("b", ""))

	state, _, changes := api.plan(scheduleState(t, config), config)
	if want := []string{"schedule_layer.0.ends_on: " + future + " => " + past}; !slices.Equal(changes, want) {
		t.Fatalf("expected the plan to move the date back, %q, got %q", want, changes)
	}
	api.apply(state, config)
	api.expectRunning("b")
}

func TestScheduleLayerEndsOn_LeavesConfigurationsWithoutItAlone(t *testing.T) {
	api := newFakeScheduleAPI(t, "Europe/Berlin")
	config := newScheduleConfig("Europe/Berlin", newScheduleLayerConfig("a", ""), newScheduleLayerConfig("b", ""))
	state := api.apply(nil, config)
	config["name"] = "renamed"
	state = api.apply(state, config)

	want := `"scheduleLayers":[` +
		`{"name":"a","startsOn":"2026-01-05T09:00","users":[{"id":1,"USER"}],"rotation":"P7D"},` +
		`{"name":"b","startsOn":"2026-01-05T09:00","users":[{"id":1,"USER"}],"rotation":"P7D"}]`
	user, err := json.Marshal(ilert.User{ID: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want = strings.ReplaceAll(want, `{"id":1,"USER"}`, string(user))
	for _, body := range api.bodies {
		if !strings.Contains(body, want) {
			t.Errorf("expected the layers to be sent as before, %s, got %s", want, body)
		}
	}

	// a layer the API no longer has is planned to be created again
	api.schedule.ScheduleLayers = api.schedule.ScheduleLayers[:1]
	state, _, changes := api.plan(state, config)
	if got := state.Attributes["schedule_layer.#"]; got != "1" || len(changes) == 0 {
		t.Errorf("expected the missing layer to be planned, got %s layers in the state and the changes %q", got, changes)
	}
}

func TestTransformScheduleResource_ExportsEndsOn(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceSchedule().Schema, map[string]any{})
	if err := transformScheduleResource(&ilert.Schedule{
		Name: "test-schedule", Timezone: "Europe/Berlin", Type: ilert.ScheduleType.Recurring,
		ScheduleLayers: []ilert.ScheduleLayer{newScheduleLayer("a", "2099-03-01T09:00"), newScheduleLayer("b", "")},
	}, d); err != nil {
		t.Fatalf("unexpected error transforming schedule: %v", err)
	}
	if got := d.Get("schedule_layer.0.ends_on"); got != "2099-03-01T09:00" {
		t.Errorf("expected the end date to be exported, got %q", got)
	}
	if got := d.Get("schedule_layer.1.ends_on"); got != "" {
		t.Errorf("expected no end date on the layer without one, got %q", got)
	}
}

func newLayerRestriction(fromDay, fromTime, toDay, toTime string) ilert.LayerRestriction {
	from := ilert.TimeOfWeek{
		DayOfWeek: fromDay,
		Time:      fromTime,
	}
	to := ilert.TimeOfWeek{
		DayOfWeek: toDay,
		Time:      toTime,
	}
	return ilert.LayerRestriction{
		From: &from,
		To:   &to,
	}
}

func newRestrictionConfig(fromDay, fromTime, toDay, toTime string) map[string]any {
	return map[string]any{
		"from": []any{
			map[string]any{
				"day_of_week": fromDay,
				"time":        fromTime,
			},
		},
		"to": []any{
			map[string]any{
				"day_of_week": toDay,
				"time":        toTime,
			},
		},
	}
}

func restrictionFromDayOrder(restrictions []any) []string {
	order := make([]string, 0, len(restrictions))
	for _, restriction := range restrictions {
		restrictionMap, ok := restriction.(map[string]any)
		if !ok {
			continue
		}
		fromList, ok := restrictionMap["from"].([]any)
		if !ok || len(fromList) == 0 {
			continue
		}
		fromMap, ok := fromList[0].(map[string]any)
		if !ok {
			continue
		}
		dayOfWeek, ok := fromMap["day_of_week"].(string)
		if ok {
			order = append(order, dayOfWeek)
		}
	}
	return order
}
