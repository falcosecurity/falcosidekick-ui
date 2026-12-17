// SPDX-License-Identifier: Apache-2.0
/*
Copyright (C) 2023 The Falco Authors.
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
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/falcosecurity/falcosidekick-ui/configuration"
	"github.com/falcosecurity/falcosidekick-ui/internal/models"
	"github.com/falcosecurity/falcosidekick-ui/internal/utils"
	"github.com/redis/go-redis/v9"
)

// Preserve FT.ADD's insert-only behavior and set the TTL in the same operation.
var addEvent = redis.NewScript(`
if redis.call("EXISTS", KEYS[1]) == 1 then
    return redis.error_reply("Document already exists")
end
redis.call("HSET", KEYS[1], unpack(ARGV, 2))
if tonumber(ARGV[1]) > 0 then
    redis.call("EXPIRE", KEYS[1], ARGV[1])
end
return 1
`)

func SetKey(client *redis.Client, event *models.Event) error {
	c := configuration.GetConfiguration()

	jsonString, err := json.Marshal(event)
	if err != nil {
		return err
	}

	of := make([]string, 0, len(event.OutputFields))

	for _, i := range event.OutputFields {
		of = append(of, fmt.Sprintf("%v", i))
	}

	key := "event:" + event.UUID
	args := []any{
		c.TTL,
		fieldRule, event.Rule,
		fieldPriority, event.Priority,
		fieldOutput, strings.ReplaceAll(utils.Escape(event.Output), ",", ""),
		fieldSource, event.Source,
		fieldTimestamp, event.Time.UnixMicro(),
		fieldTags, utils.Escape(strings.Join(event.Tags, ",")),
		fieldJSON, jsonString,
		fieldOutputFields, utils.Escape(strings.Join(of, ",")),
		"uuid", event.UUID,
	}
	if event.Hostname != "" {
		args = append(args, fieldHostname, utils.Escape(event.Hostname))
	}
	return addEvent.Run(context.Background(), client, []string{key}, args...).Err()
}
