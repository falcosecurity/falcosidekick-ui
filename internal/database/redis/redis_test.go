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
	config := configuration.CreateConfiguration()
	config.RedisServer = addr
	c := CreateClient()
	defer c.Close()
	CreateIndex(c)
	CreateIndex(c)
	ctx := t.Context()
	args := &models.Arguments{Source: "testsource", Limit: 1}
	for i, id := range []string{"older", "newer"} {
		event := &models.Event{
			UUID:     id,
			Time:     time.Now().Add(time.Duration(i) * time.Second),
			Source:   args.Source,
			Priority: "Warning",
			Rule:     "Test Rule",
			Hostname: "test.host",
			Tags:     []string{"shell", "container"},
		}
		key := "event:" + id
		config.TTL = i * 60
		if err := SetKey(c, event); err != nil {
			t.Fatal(err)
		}
		defer c.Del(ctx, key)
		event.Rule = "Duplicate"
		if err := SetKey(c, event); err == nil {
			t.Fatal("duplicate event accepted")
		}
		ttl, err := c.TTL(ctx, key).Result()
		if err != nil || (i == 0 && ttl != -1) || (i == 1 && (ttl <= 0 || ttl > time.Minute)) {
			t.Fatalf("TTL for %s: %v, %v", id, ttl, err)
		}
	}
	for page, want := range []string{"newer", "older"} {
		args.Page = page
		result, err := SearchKey(c, args)
		if err != nil || result.Stats.All != 2 || result.Stats.Return != 1 || result.Results.(models.Events)[0].UUID != want {
			t.Errorf("page %d: %+v, %v", page, result, err)
		}
	}
	result, err := CountKey(c, args)
	if err != nil || result.Stats.All != 2 {
		t.Errorf("count: %+v, %v", result, err)
	}
	groups := map[string]string{
		fieldTags:     "shell",
		fieldHostname: "test.host",
		fieldRule:     "Test Rule",
		fieldPriority: "Warning",
		fieldSource:   args.Source,
	}
	for field, want := range groups {
		args.GroupBy = field
		result, err := CountKeyBy(c, args)
		if err != nil || result.Results.(models.Aggregation)[want] != 2 {
			t.Errorf("group by %s: %+v, %v", field, result, err)
		}
	}
}
