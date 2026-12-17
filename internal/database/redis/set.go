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
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/falcosecurity/falcosidekick-ui/configuration"
	"github.com/falcosecurity/falcosidekick-ui/internal/models"
	"github.com/falcosecurity/falcosidekick-ui/internal/utils"
	"github.com/redis/go-redis/v9"
)

func SetKey(client *redis.Client, event *models.Event) error {
	return setKey(client, event, time.Duration(configuration.GetConfiguration().TTL)*time.Second)
}

func setKey(client *redis.Client, event *models.Event, ttl time.Duration) error {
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
	ctx := context.Background()
	// WATCH prevents concurrent submissions from replacing an existing event.
	return client.Watch(ctx, func(tx *redis.Tx) error {
		exists, err := tx.Exists(ctx, key).Result()
		if err != nil {
			return err
		}
		if exists != 0 {
			return errors.New("event already exists")
		}
		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			pipe.HSet(ctx, key, args...)
			if ttl > 0 {
				pipe.Expire(ctx, key, ttl)
			}
			return nil
		})
		return err
	}, key)
}
