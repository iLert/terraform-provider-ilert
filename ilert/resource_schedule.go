package ilert

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"
	_ "time/tzdata" // the timezones of schedules, for systems that come without them

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/iLert/ilert-go/v4"
)

func resourceSchedule() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"name": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringLenBetween(1, 255),
			},
			"timezone": {
				Type:     schema.TypeString,
				Required: true,
			},
			"type": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice(ilert.ScheduleTypeAll, false),
			},
			"schedule_layer": {
				Type:     schema.TypeList,
				Optional: true,
				MinItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringLenBetween(1, 255),
						},
						"starts_on": {
							Type:     schema.TypeString,
							Required: true,
						},
						"ends_on": {
							// Not computed, since the plan would then hide an end date set outside of
							// Terraform, and removing the argument would no longer remove the date.
							Type:             schema.TypeString,
							Optional:         true,
							DiffSuppressFunc: suppressEquivalentLocalDateTimeDiff,
						},
						"user": {
							Type:     schema.TypeList,
							Required: true,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"id": {
										Type:     schema.TypeString,
										Required: true,
									},
									"first_name": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"last_name": {
										Type:     schema.TypeString,
										Optional: true,
									},
								},
							},
						},
						"rotation": {
							Type:     schema.TypeString,
							Required: true,
						},
						"restriction_type": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"restriction": {
							Type:     schema.TypeList,
							Optional: true,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"from": {
										Type:     schema.TypeList,
										Required: true,
										MinItems: 1,
										MaxItems: 1,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"day_of_week": {
													Type:         schema.TypeString,
													Required:     true,
													ValidateFunc: validation.StringInSlice(ilert.DayOfWeekAll, false),
												},
												"time": {
													Type:     schema.TypeString,
													Required: true,
												},
											},
										},
									},
									"to": {
										Type:     schema.TypeList,
										Required: true,
										MinItems: 1,
										MaxItems: 1,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"day_of_week": {
													Type:         schema.TypeString,
													Required:     true,
													ValidateFunc: validation.StringInSlice(ilert.DayOfWeekAll, false),
												},
												"time": {
													Type:     schema.TypeString,
													Required: true,
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
			"shift": {
				Type:     schema.TypeList,
				Optional: true,
				MinItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"user": {
							Type:     schema.TypeString,
							Required: true,
						},
						"start": {
							Type:     schema.TypeString,
							Required: true,
						},
						"end": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"show_gaps": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"default_shift_duration": {
				Type: schema.TypeString,
				// Computed as well as optional: the API always answers with a duration, and
				// without this a configuration that leaves the field out would report the
				// value the API returned as a diff on every plan.
				Optional: true,
				Computed: true,
			},
			"current_shift": {
				Type:     schema.TypeList,
				Optional: true,
				MinItems: 1,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"user": {
							Type:     schema.TypeString,
							Required: true,
						},
						"start": {
							Type:     schema.TypeString,
							Required: true,
						},
						"end": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"next_shift": {
				Type:     schema.TypeList,
				Optional: true,
				MinItems: 1,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"user": {
							Type:     schema.TypeString,
							Required: true,
						},
						"start": {
							Type:     schema.TypeString,
							Required: true,
						},
						"end": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"team": {
				// TypeSet, not TypeList: the API returns teams sorted by id, so an
				// ordered list produces a permanent diff whenever the config order
				// differs from that.
				Type:     schema.TypeSet,
				Optional: true,
				MinItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"name": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.StringLenBetween(1, 255),
						},
					},
				},
			},
		},
		CreateContext: resourceScheduleCreate,
		ReadContext:   resourceScheduleRead,
		UpdateContext: resourceScheduleUpdate,
		DeleteContext: resourceScheduleDelete,
		Exists:        resourceScheduleExists,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Read:   schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
	}
}

func buildSchedule(d *schema.ResourceData) (*ilert.Schedule, error) {
	name := d.Get("name").(string)
	timezone := d.Get("timezone").(string)
	scheduleType := d.Get("type").(string)

	schedule := &ilert.Schedule{
		Name:     name,
		Timezone: timezone,
		Type:     scheduleType,
	}

	if val, ok := d.GetOk("schedule_layer"); ok && scheduleType == ilert.ScheduleType.Recurring {
		vL := val.([]any)
		sdl := make([]ilert.ScheduleLayer, 0)
		ended := make([]ilert.ScheduleLayer, 0)
		for _, m := range vL {
			v := m.(map[string]any)
			sd := ilert.ScheduleLayer{
				Name:     v["name"].(string),
				StartsOn: v["starts_on"].(string),
				Rotation: v["rotation"].(string),
			}
			if v["ends_on"] != nil && v["ends_on"].(string) != "" {
				sd.EndsOn = v["ends_on"].(string)
			}

			usr := make([]ilert.User, 0)
			uL := v["user"].([]any)
			for _, u := range uL {
				v := u.(map[string]any)
				uid, err := strconv.ParseInt(v["id"].(string), 10, 64)
				if err != nil {
					log.Printf("[ERROR] Could not parse user id %s", err.Error())
					return nil, unconvertibleIDErr(v["id"].(string), err)
				}
				us := ilert.User{
					ID: uid,
				}
				if v["first_name"] != nil && v["first_name"].(string) != "" {
					us.FirstName = v["first_name"].(string)
				}
				if v["last_name"] != nil && v["last_name"].(string) != "" {
					us.LastName = v["last_name"].(string)
				}
				usr = append(usr, us)
			}
			sd.Users = usr

			if v["restriction_type"] != nil && v["restriction_type"].(string) != "" {
				sd.RestrictionType = v["restriction_type"].(string)
			}

			if v["restriction"] != nil {
				rns := make([]ilert.LayerRestriction, 0)
				rL := v["restriction"].([]any)
				for _, r := range rL {
					v := r.(map[string]any)

					fL := v["from"].([]any)
					f := fL[0].(map[string]any)
					from := ilert.TimeOfWeek{
						DayOfWeek: f["day_of_week"].(string),
						Time:      f["time"].(string),
					}

					tL := v["to"].([]any)
					t := tL[0].(map[string]any)
					to := ilert.TimeOfWeek{
						DayOfWeek: t["day_of_week"].(string),
						Time:      t["time"].(string),
					}

					rn := ilert.LayerRestriction{
						From: &from,
						To:   &to,
					}

					rns = append(rns, rn)
				}
				sd.Restrictions = rns
			}

			// The API replaces all layers when the list differs from the running ones, so
			// sending a layer that has ended would create it again, and the others with it.
			if scheduleLayerHasEnded(v, timezone) {
				ended = append(ended, sd)
				continue
			}
			sdl = append(sdl, sd)
		}
		// Without any layer left the client omits the list, which a new schedule is rejected
		// for and which keeps the running layers of an existing one. The ended layers are
		// sent then, the API ends them right away.
		if len(sdl) == 0 && (d.Id() == "" || hasRunningScheduleLayer(d)) {
			sdl = ended
		}
		schedule.ScheduleLayers = sdl
	}

	if val, ok := d.GetOk("shift"); ok && scheduleType == ilert.ScheduleType.Static {
		vL := val.([]any)
		shs := make([]ilert.Shift, 0)
		for _, s := range vL {
			v := s.(map[string]any)
			userID, err := strconv.ParseInt(v["user"].(string), 10, 64)
			if err != nil {
				log.Printf("[ERROR] Could not parse user id %s", err.Error())
				return nil, unconvertibleIDErr(v["user"].(string), err)
			}
			us := ilert.User{
				ID: userID,
			}
			sh := ilert.Shift{
				User:  us,
				Start: v["start"].(string),
				End:   v["end"].(string),
			}
			shs = append(shs, sh)
		}
		schedule.Shifts = shs
	}

	if val, ok := d.GetOk("show_gaps"); ok {
		schedule.ShowGaps = val.(bool)
	}

	if val, ok := d.GetOk("default_shift_duration"); ok {
		schedule.DefaultShiftDuration = val.(string)
	}

	if val, ok := d.GetOk("current_shift"); ok {
		if vL, ok := val.([]any); ok && len(vL) > 0 && vL[0] != nil {
			tmp := &ilert.Shift{}
			if v, ok := vL[0].(map[string]any); ok && len(v) > 0 {
				usr := ilert.User{
					ID: int64(v["user"].(int)),
				}
				tmp.User = usr
				tmp.Start = v["start"].(string)
				tmp.End = v["end"].(string)
				schedule.CurrentShift = tmp
			} else {
				schedule.CurrentShift = nil
			}
		}
	}

	if val, ok := d.GetOk("next_shift"); ok {
		if vL, ok := val.([]any); ok && len(vL) > 0 && vL[0] != nil {
			tmp := &ilert.Shift{}
			if v, ok := vL[0].(map[string]any); ok && len(v) > 0 {
				usr := ilert.User{
					ID: int64(v["user"].(int)),
				}
				tmp.User = usr
				tmp.Start = v["start"].(string)
				tmp.End = v["end"].(string)
				schedule.NextShift = tmp
			} else {
				schedule.NextShift = nil
			}
		}
	}

	if val, ok := d.GetOk("team"); ok {
		vL := val.(*schema.Set).List()
		tms := make([]ilert.TeamShort, 0)
		for _, m := range vL {
			v := m.(map[string]any)
			tm := ilert.TeamShort{
				ID: int64(v["id"].(int)),
			}
			if v["name"] != nil && v["name"].(string) != "" {
				tm.Name = v["name"].(string)
			}
			tms = append(tms, tm)
		}
		schedule.Teams = tms
	} else if d.HasChange("team") {
		// All team blocks removed. The API only clears teams on an explicit empty
		// array; an omitted or null field leaves them untouched. HasChange keeps
		// this to schedules whose teams were actually dropped from the config:
		// without it every update on a config that never declared a team block
		// would clear the teams assigned to it elsewhere.
		schedule.Teams = []ilert.TeamShort{}
	}

	return schedule, nil
}

func resourceScheduleCreate(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	client := m.(*ilert.Client)

	schedule, err := buildSchedule(d)
	if err != nil {
		log.Printf("[ERROR] Building schedule error %s", err.Error())
		return diag.FromErr(err)
	}

	log.Printf("[INFO] Creating schedule %s", schedule.Name)

	result := &ilert.CreateScheduleOutput{}
	err = resource.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *resource.RetryError {
		r, err := client.CreateSchedule(&ilert.CreateScheduleInput{Schedule: schedule})
		if err != nil {
			if _, ok := err.(*ilert.RetryableAPIError); ok {
				log.Printf("[ERROR] Creating ilert schedule error '%s', so retry again", err.Error())
				time.Sleep(2 * time.Second)
				return resource.RetryableError(fmt.Errorf("waiting for schedule to be created, error: %s", err.Error()))
			}
			return resource.NonRetryableError(fmt.Errorf("could not create a schedule with ID %s, error: %s", d.Id(), err.Error()))
		}
		result = r
		return nil
	})
	if err != nil {
		log.Printf("[ERROR] Creating ilert schedule error %s", err.Error())
		return diag.FromErr(err)
	}
	if result == nil || result.Schedule == nil {
		log.Printf("[ERROR] Creating ilert schedule error: empty response")
		return diag.Errorf("schedule response is empty")
	}

	d.SetId(strconv.FormatInt(result.Schedule.ID, 10))

	return resourceScheduleRead(ctx, d, m)
}

func resourceScheduleRead(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	client := m.(*ilert.Client)

	scheduleID, err := strconv.ParseInt(d.Id(), 10, 64)
	if err != nil {
		log.Printf("[ERROR] Could not parse schedule id %s", err.Error())
		return diag.FromErr(unconvertibleIDErr(d.Id(), err))
	}
	log.Printf("[DEBUG] Reading schedule: %s", d.Id())
	result := &ilert.GetScheduleOutput{}
	err = resource.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *resource.RetryError {
		includes := make([]*string, 0)
		if d.Get("type").(string) == "RECURRING" {
			includes = append(includes, ilert.String("scheduleLayers"), ilert.String("nextShift"), ilert.String("currentShift"))
		} else if d.Get("type").(string) == "STATIC" {
			includes = append(includes, ilert.String("shifts"))
		}
		r, err := client.GetSchedule(&ilert.GetScheduleInput{ScheduleID: ilert.Int64(scheduleID), Include: includes})
		if err != nil {
			if _, ok := err.(*ilert.NotFoundAPIError); ok {
				log.Printf("[WARN] Removing schedule %s from state because it no longer exist", d.Id())
				d.SetId("")
				return nil
			}
			if _, ok := err.(*ilert.RetryableAPIError); ok {
				time.Sleep(2 * time.Second)
				return resource.RetryableError(fmt.Errorf("waiting for schedule with id '%s' to be read, error: %s", d.Id(), err.Error()))
			}
			return resource.NonRetryableError(fmt.Errorf("could not read an schedule with ID %s, error: %s", d.Id(), err.Error()))
		}
		result = r
		return nil
	})

	if err != nil {
		log.Printf("[ERROR] Reading ilert schedule error: %s", err.Error())
		return diag.FromErr(err)
	}

	if result == nil || result.Schedule == nil {
		log.Printf("[ERROR] Reading ilert schedule error: empty response")
		return diag.Errorf("schedule response is empty")
	}

	err = transformScheduleResource(result.Schedule, d)
	if err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceScheduleUpdate(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	client := m.(*ilert.Client)

	schedule, err := buildSchedule(d)
	if err != nil {
		log.Printf("[ERROR] Building schedule error %s", err.Error())
		return diag.FromErr(err)
	}

	scheduleID, err := strconv.ParseInt(d.Id(), 10, 64)
	if err != nil {
		log.Printf("[ERROR] Could not parse schedule id %s", err.Error())
		return diag.FromErr(unconvertibleIDErr(d.Id(), err))
	}
	log.Printf("[DEBUG] Updating schedule: %s", d.Id())

	err = resource.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *resource.RetryError {
		_, err = client.UpdateSchedule(&ilert.UpdateScheduleInput{Schedule: schedule, ScheduleID: ilert.Int64(scheduleID)})
		if err != nil {
			if _, ok := err.(*ilert.RetryableAPIError); ok {
				time.Sleep(2 * time.Second)
				return resource.RetryableError(fmt.Errorf("waiting for schedule with id '%s' to be updated, error: %s", d.Id(), err.Error()))
			}
			return resource.NonRetryableError(fmt.Errorf("could not update an schedule with ID %s, error: %s", d.Id(), err.Error()))
		}
		return nil
	})

	if err != nil {
		log.Printf("[ERROR] Updating ilert schedule error %s", err.Error())
		return diag.FromErr(err)
	}

	return resourceScheduleRead(ctx, d, m)
}

func resourceScheduleDelete(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	client := m.(*ilert.Client)

	scheduleID, err := strconv.ParseInt(d.Id(), 10, 64)
	if err != nil {
		log.Printf("[ERROR] Could not parse schedule id %s", err.Error())
		return diag.FromErr(unconvertibleIDErr(d.Id(), err))
	}
	log.Printf("[DEBUG] Deleting schedule: %s", d.Id())
	err = resource.RetryContext(ctx, d.Timeout(schema.TimeoutDelete), func() *resource.RetryError {
		_, err = client.DeleteSchedule(&ilert.DeleteScheduleInput{ScheduleID: ilert.Int64(scheduleID)})
		if err != nil {
			if _, ok := err.(*ilert.RetryableAPIError); ok {
				time.Sleep(2 * time.Second)
				return resource.RetryableError(fmt.Errorf("waiting for schedule with id '%s' to be deleted, error: %s", d.Id(), err.Error()))
			}
			return resource.NonRetryableError(fmt.Errorf("could not delete an schedule with ID %s, error: %s", d.Id(), err.Error()))
		}
		return nil
	})
	if err != nil {
		log.Printf("[ERROR] Deleting ilert schedule error %s", err.Error())
		return diag.FromErr(err)
	}

	d.SetId("")
	return nil
}

func resourceScheduleExists(d *schema.ResourceData, m any) (bool, error) {
	client := m.(*ilert.Client)

	scheduleID, err := strconv.ParseInt(d.Id(), 10, 64)
	if err != nil {
		log.Printf("[ERROR] Could not parse schedule id %s", err.Error())
		return false, unconvertibleIDErr(d.Id(), err)
	}
	log.Printf("[DEBUG] Reading schedule: %s", d.Id())
	ctx := context.Background()
	result := false
	err = resource.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *resource.RetryError {
		_, err := client.GetSchedule(&ilert.GetScheduleInput{ScheduleID: ilert.Int64(scheduleID)})
		if err != nil {
			if _, ok := err.(*ilert.NotFoundAPIError); ok {
				result = false
				return nil
			}
			if _, ok := err.(*ilert.RetryableAPIError); ok {
				log.Printf("[ERROR] Reading ilert schedule error '%s', so retry again", err.Error())
				time.Sleep(2 * time.Second)
				return resource.RetryableError(fmt.Errorf("waiting for schedule to be read, error: %s", err.Error()))
			}
			return resource.NonRetryableError(fmt.Errorf("could not read a schedule with ID %s, error: %s", d.Id(), err.Error()))
		}
		result = true
		return nil
	})

	if err != nil {
		log.Printf("[ERROR] Reading ilert schedule error: %s", err.Error())
		return false, err
	}
	return result, nil
}

func transformScheduleResource(schedule *ilert.Schedule, d *schema.ResourceData) error {

	d.Set("name", schedule.Name)
	d.Set("timezone", schedule.Timezone)
	d.Set("type", schedule.Type)

	layers, err := flattenScheduleLayerList(schedule.ScheduleLayers, d)
	if err != nil {
		return fmt.Errorf("[ERROR] Error flattening schedule layers: %s", err.Error())
	}
	if err := d.Set("schedule_layer", layers); err != nil {
		return fmt.Errorf("[ERROR] Error setting schedule layers: %s", err.Error())
	}

	shifts, err := flattenShiftList(schedule.Shifts)
	if err != nil {
		return fmt.Errorf("[ERROR] Error flattening shifts: %s", err.Error())
	}
	if err := d.Set("shift", shifts); err != nil {
		return fmt.Errorf("[ERROR] Error setting shifts: %s", err.Error())
	}

	d.Set("show_gaps", schedule.ShowGaps)

	d.Set("default_shift_duration", schedule.DefaultShiftDuration)

	if schedule.CurrentShift != nil {
		d.Set("current_shift", []any{
			map[string]any{
				"user":  schedule.CurrentShift.User,
				"start": schedule.CurrentShift.Start,
				"end":   schedule.CurrentShift.End,
			},
		})
	} else {
		d.Set("current_shift", []any{})
	}

	if schedule.NextShift != nil {
		d.Set("next_shift", []any{
			map[string]any{
				"user":  schedule.NextShift.User,
				"start": schedule.NextShift.Start,
				"end":   schedule.NextShift.End,
			},
		})
	} else {
		d.Set("next_shift", []any{})
	}

	teams, err := flattenTeamShortList(schedule.Teams, d)
	if err != nil {
		log.Printf("[ERROR] Error flattening teams: %s", err.Error())
		return nil
	}
	if err := d.Set("team", teams); err != nil {
		log.Printf("[ERROR] Error setting teams: %s", err.Error())
		return nil
	}

	return nil
}

// scheduleLayerHasEnded reports whether the end date of a layer has passed. Like the API
// it compares local times in the timezone of the schedule, to the minute. A timezone Go
// does not know, such as an offset, counts as the last one on earth to reach the date: a
// layer taken for ended too early would be removed from the schedule while it is running.
func scheduleLayerHasEnded(layer map[string]any, timezone string) bool {
	endsOn, _ := layer["ends_on"].(string)
	end, ok := parseLocalDateTime(endsOn)
	if !ok {
		return false
	}
	location, err := time.LoadLocation(timezone)
	if err != nil {
		location = time.FixedZone("UTC-12", -12*60*60)
	}
	now, ok := parseLocalDateTime(time.Now().In(location).Format("2006-01-02T15:04"))
	return ok && !end.After(now)
}

// hasRunningScheduleLayer reports whether the state has a layer that has not ended.
func hasRunningScheduleLayer(d *schema.ResourceData) bool {
	layers, _ := d.GetChange("schedule_layer")
	timezone, _ := d.GetChange("timezone")
	for _, l := range layers.([]any) {
		layer, _ := l.(map[string]any)
		if !scheduleLayerHasEnded(layer, timezone.(string)) {
			return true
		}
	}
	return false
}

// alignScheduleLayers returns the layer of the API for each layer in the state, or nil if
// there is none. They are matched by index, skipping the ones that have ended, which the
// API no longer returns. If it returns more layers than are left, an ended one may have
// been extended outside of Terraform, which is recognized by its name.
func alignScheduleLayers(list []ilert.ScheduleLayer, stateLayers []any, timezone string) []*ilert.ScheduleLayer {
	ended := make([]bool, len(stateLayers))
	surplus := len(list)
	for i, l := range stateLayers {
		layer, _ := l.(map[string]any)
		ended[i] = scheduleLayerHasEnded(layer, timezone)
		if !ended[i] {
			surplus--
		}
	}

	aligned := make([]*ilert.ScheduleLayer, len(stateLayers))
	next := 0
	for i, l := range stateLayers {
		if next == len(list) {
			break
		}
		if ended[i] {
			layer, _ := l.(map[string]any)
			if surplus <= 0 || layer["name"] != list[next].Name {
				continue
			}
			surplus--
		}
		aligned[i] = &list[next]
		next++
	}
	return aligned
}

func flattenScheduleLayerList(list []ilert.ScheduleLayer, d *schema.ResourceData) ([]any, error) {
	results := make([]any, 0)
	if val, ok := d.GetOk("schedule_layer"); ok && len(val.([]any)) > 0 {
		vL := val.([]any)
		timezone := d.Get("timezone").(string)
		for i, item := range alignScheduleLayers(list, vL, timezone) {
			if vL[i] != nil {
				layerConfig, _ := vL[i].(map[string]any)
				if item == nil {
					// an ended layer stays in the state, any other was removed
					if scheduleLayerHasEnded(layerConfig, timezone) {
						results = append(results, layerConfig)
					}
					continue
				}
				result := make(map[string]any)
				result["name"] = item.Name
				result["starts_on"] = item.StartsOn
				if item.EndsOn != "" {
					result["ends_on"] = item.EndsOn
				}

				var user []any
				if layerConfig != nil {
					user, _ = layerConfig["user"].([]any)
				}

				users, err := flattenResponderUserShortList(item.Users, user)
				if err != nil {
					return nil, err
				}
				result["user"] = users

				result["rotation"] = item.Rotation
				if item.RestrictionType != "" {
					result["restriction_type"] = item.RestrictionType
				}

				var restrConfig []any
				if layerConfig != nil {
					restrConfig, _ = layerConfig["restriction"].([]any)
				}
				restr, err := flattenRestrictionListSorted(item.Restrictions, restrConfig)
				if err != nil {
					return nil, err
				}
				result["restriction"] = restr

				results = append(results, result)
			}
		}
	} else if d.Id() == "" {
		for _, item := range list {
			result := make(map[string]any)
			result["name"] = item.Name
			result["starts_on"] = item.StartsOn
			if item.EndsOn != "" {
				result["ends_on"] = item.EndsOn
			}

			users, err := flattenUserShortList(item.Users)
			if err != nil {
				return nil, err
			}
			result["user"] = users

			result["rotation"] = item.Rotation
			if item.RestrictionType != "" {
				result["restriction_type"] = item.RestrictionType
			}

			restr, err := flattenRestrictionList(item.Restrictions)
			if err != nil {
				return nil, err
			}
			result["restriction"] = restr

			results = append(results, result)
		}
	}

	return results, nil
}

func flattenUserShortList(list []ilert.User) ([]any, error) {
	if list == nil {
		return make([]any, 0), nil
	}

	results := make([]any, 0)
	for _, item := range list {
		result := make(map[string]any)
		result["id"] = strconv.Itoa(int(item.ID))
		if item.FirstName != "" {
			result["first_name"] = item.FirstName
		}
		if item.LastName != "" {
			result["last_name"] = item.LastName
		}
		results = append(results, result)
	}

	return results, nil
}

func flattenResponderUserShortList(list []ilert.User, user []any) ([]any, error) {
	if list == nil || user == nil || len(user) <= 0 {
		return make([]any, 0), nil
	}

	results := make([]any, 0)
	for i, item := range list {
		result := make(map[string]any)
		result["id"] = strconv.Itoa(int(item.ID))
		var ufn, uln any
		if len(user) > 0 && i < len(user) && user[i] != nil && len(user[i].(map[string]any)) > 0 {
			ufn = user[i].(map[string]any)["first_name"]
			uln = user[i].(map[string]any)["last_name"]
		}
		if item.FirstName != "" && ufn != nil && ufn.(string) != "" {
			result["first_name"] = item.FirstName
		}
		if item.LastName != "" && uln != nil && uln.(string) != "" {
			result["last_name"] = item.LastName
		}
		results = append(results, result)
	}

	return results, nil
}

func flattenRestrictionList(list []ilert.LayerRestriction) ([]any, error) {
	if list == nil {
		return make([]any, 0), nil
	}

	results := make([]any, 0)
	for _, item := range list {
		flattenedRestriction, ok := flattenRestriction(item)
		if !ok {
			continue
		}
		results = append(results, flattenedRestriction)
	}

	return results, nil
}

func flattenRestrictionListSorted(list []ilert.LayerRestriction, configRestrictions []any) ([]any, error) {
	if list == nil {
		return make([]any, 0), nil
	}

	if len(configRestrictions) == 0 {
		return flattenRestrictionList(list)
	}

	indexByKey := make(map[string][]int)
	for i, item := range list {
		if item.From == nil || item.To == nil {
			continue
		}
		key := buildRestrictionKey(item.From.DayOfWeek, item.From.Time, item.To.DayOfWeek, item.To.Time)
		indexByKey[key] = append(indexByKey[key], i)
	}

	used := make([]bool, len(list))
	results := make([]any, 0, len(list))

	for _, cfg := range configRestrictions {
		cfgMap, ok := cfg.(map[string]any)
		if !ok || cfgMap == nil {
			continue
		}

		fromList, ok := cfgMap["from"].([]any)
		if !ok || len(fromList) == 0 || fromList[0] == nil {
			continue
		}
		toList, ok := cfgMap["to"].([]any)
		if !ok || len(toList) == 0 || toList[0] == nil {
			continue
		}

		fromMap, ok := fromList[0].(map[string]any)
		if !ok || fromMap == nil {
			continue
		}
		toMap, ok := toList[0].(map[string]any)
		if !ok || toMap == nil {
			continue
		}

		fromDay, ok := fromMap["day_of_week"].(string)
		if !ok {
			continue
		}
		fromTime, ok := fromMap["time"].(string)
		if !ok {
			continue
		}
		toDay, ok := toMap["day_of_week"].(string)
		if !ok {
			continue
		}
		toTime, ok := toMap["time"].(string)
		if !ok {
			continue
		}

		key := buildRestrictionKey(fromDay, fromTime, toDay, toTime)
		indexes, ok := indexByKey[key]
		if !ok || len(indexes) == 0 {
			continue
		}

		matchIndex := indexes[0]
		indexByKey[key] = indexes[1:]
		used[matchIndex] = true

		restr, ok := flattenRestriction(list[matchIndex])
		if !ok {
			continue
		}
		results = append(results, restr)
	}

	for i, item := range list {
		if used[i] {
			continue
		}
		restr, ok := flattenRestriction(item)
		if !ok {
			continue
		}
		results = append(results, restr)
	}

	return results, nil
}

func flattenRestriction(item ilert.LayerRestriction) (map[string]any, bool) {
	if item.From == nil || item.To == nil {
		return nil, false
	}

	result := make(map[string]any)

	fromL := []any{
		map[string]any{
			"day_of_week": item.From.DayOfWeek,
			"time":        item.From.Time,
		},
	}
	toL := []any{
		map[string]any{
			"day_of_week": item.To.DayOfWeek,
			"time":        item.To.Time,
		},
	}

	result["from"] = fromL
	result["to"] = toL

	return result, true
}

func buildRestrictionKey(fromDayOfWeek, fromTime, toDayOfWeek, toTime string) string {
	return fromDayOfWeek + "|" + fromTime + "|" + toDayOfWeek + "|" + toTime
}

func flattenShiftList(list []ilert.Shift) ([]any, error) {
	if list == nil {
		return make([]any, 0), nil
	}

	results := make([]any, 0)
	for _, item := range list {
		result := make(map[string]any)
		result["user"] = strconv.Itoa(int(item.User.ID))
		result["start"] = item.Start
		result["end"] = item.End

		results = append(results, result)
	}

	return results, nil
}
