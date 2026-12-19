// SPDX-License-Identifier: Apache-2.0
/*
Copyright (C) 2026 The Falco Authors.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
    http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package redis

import (
	"crypto/rand"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/falcosecurity/falcosidekick-ui/configuration"
	"github.com/falcosecurity/falcosidekick-ui/internal/models"
)

func TestEventIndex(t *testing.T) {
	addr := os.Getenv("REDIS_TEST_ADDR")
	if addr == "" {
		t.Skip("set REDIS_TEST_ADDR to a disposable Redis instance with Search")
	}
	c := newClient(&configuration.Configuration{RedisServer: addr})
	defer c.Close()
	for range 2 {
		if err := CreateIndex(c); err != nil {
			t.Fatal(err)
		}
	}

	ctx := t.Context()
	source := "test" + randomID()
	const rule = "Terminal shell in container"
	now := time.Now()
	older := models.Event{
		UUID: randomID(), Time: now.Add(-time.Hour), Source: source,
		Priority: "Notice", Rule: "Read sensitive file (user-space)",
		Hostname: "other.host", Tags: []string{"file"},
	}
	newer := models.Event{
		UUID: randomID(), Time: now, Source: source,
		Priority: "Warning", Rule: rule, Output: "Running bash",
		Hostname: "test.host", Tags: []string{"shell", "container"},
	}
	for _, event := range []models.Event{older, newer} {
		key := "event:" + event.UUID
		if err := setKey(c, &event, time.Minute); err != nil {
			t.Fatal(err)
		}
		defer c.Del(ctx, key)
		event.Rule = "Duplicate"
		if err := setKey(c, &event, 0); err == nil {
			t.Fatal("duplicate event accepted")
		}
		ttl, err := c.TTL(ctx, key).Result()
		if err != nil || ttl <= 0 || ttl > time.Minute {
			t.Fatalf("TTL for %s: %v, %v", key, ttl, err)
		}
	}

	for ruleFilter, want := range map[string]int64{older.Rule: 1, older.Rule + "," + newer.Rule: 2} {
		result, err := CountKey(c, &models.Arguments{Source: source, Rule: ruleFilter})
		if err != nil || result.Stats.All != want {
			t.Errorf("rules %q: %+v, %v", ruleFilter, result, err)
		}
	}

	for page, want := range []string{newer.UUID, older.UUID} {
		result, err := SearchKey(c, &models.Arguments{Source: source, Page: page, Limit: 1})
		if err != nil || result.Stats.All != 2 || result.Stats.Return != 1 || result.Results.(models.Events)[0].UUID != want {
			t.Errorf("page %d: %+v, %v", page, result, err)
		}
	}

	filters := map[string]models.Arguments{
		fieldRule:     {Rule: rule},
		fieldHostname: {Hostname: newer.Hostname},
		fieldTags:     {Tags: "container"},
		fieldPriority: {Priority: newer.Priority},
		"filter":      {Filter: "bash"},
		"since":       {Since: "5m"},
	}
	for name, args := range filters {
		t.Run(name, func(t *testing.T) {
			args.Source = source
			args.Limit = 10
			result, err := SearchKey(c, &args)
			if err != nil || result.Stats.All != 1 || result.Stats.Return != 1 || result.Results.(models.Events)[0].UUID != newer.UUID {
				t.Errorf("search: %+v, %v", result, err)
			}
			count, err := CountKey(c, &args)
			if err != nil || count.Stats.All != 1 {
				t.Errorf("count: %+v, %v", count, err)
			}
			args.GroupBy = fieldRule
			grouped, err := CountKeyBy(c, &args)
			if err != nil || grouped.Stats.All != 1 || grouped.Results.(models.Aggregation)[rule] != 1 {
				t.Errorf("grouped: %+v, %v", grouped, err)
			}
		})
	}
	groups := map[string]string{
		fieldTags:     "shell",
		fieldHostname: newer.Hostname,
		fieldRule:     rule,
		fieldPriority: newer.Priority,
		fieldSource:   source,
	}
	for field, want := range groups {
		result, err := CountKeyBy(c, &models.Arguments{Source: source, Rule: rule, GroupBy: field})
		if err != nil || result.Results.(models.Aggregation)[want] != 1 {
			t.Errorf("group by %s: %+v, %v", field, result, err)
		}
	}

	permanent := models.Event{UUID: randomID(), Time: now, Source: "test" + randomID(), Rule: "Don’t touch"}
	if err := setKey(c, &permanent, 0); err != nil {
		t.Fatal(err)
	}
	key := "event:" + permanent.UUID
	defer c.Del(ctx, key)
	result, err := SearchKey(c, &models.Arguments{Source: permanent.Source, Rule: permanent.Rule, Limit: 1})
	if err != nil || result.Stats.All != 1 || result.Stats.Return != 1 || result.Results.(models.Events)[0].UUID != permanent.UUID {
		t.Errorf("Unicode rule filter: %+v, %v", result, err)
	}
	if ttl, err := c.TTL(ctx, key).Result(); err != nil || ttl != -1 {
		t.Errorf("expected a persistent key, got TTL %v, %v", ttl, err)
	}
}

func randomID() string {
	var b [16]byte
	rand.Read(b[:])
	return fmt.Sprintf("%x", b)
}
