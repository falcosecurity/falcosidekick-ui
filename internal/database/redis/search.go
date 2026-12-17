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

	"github.com/falcosecurity/falcosidekick-ui/internal/models"
	"github.com/redis/go-redis/v9"
)

// Use the server default for search and aggregation. The typed helpers add
// a DIALECT argument that RediSearch 2.2 does not support.
func search(client *redis.Client, args *models.Arguments, offset, limit int) (models.Results, error) {
	reply, err := runQuery(args, func(query string) ([]any, error) {
		command := []any{"FT.SEARCH", indexName, query}
		if limit > 0 {
			command = append(command, "RETURN", 1, fieldJSON, "SORTBY", fieldTimestamp, "DESC")
		}
		command = append(command, "LIMIT", offset, limit)
		return client.Do(context.Background(), command...).Slice()
	})
	if err != nil {
		return models.Results{}, err
	}
	if len(reply)%2 != 1 {
		return models.Results{}, fmt.Errorf("unexpected FT.SEARCH response length %d", len(reply))
	}
	total, ok := reply[0].(int64)
	if !ok {
		return models.Results{}, fmt.Errorf("unexpected FT.SEARCH count %T", reply[0])
	}
	result := models.Results{Stats: models.Statistics{All: total}}
	if limit == 0 {
		return result, nil
	}
	events := make(models.Events, 0, len(reply)/2)
	for i := 2; i < len(reply); i += 2 {
		fields, ok := reply[i].([]any)
		if !ok || len(fields) != 2 || fields[0] != fieldJSON {
			return models.Results{}, fmt.Errorf("missing JSON for document %v", reply[i-1])
		}
		data, ok := fields[1].(string)
		if !ok {
			return models.Results{}, fmt.Errorf("invalid JSON field for document %v", reply[i-1])
		}
		var event models.Event
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			return models.Results{}, err
		}
		events = append(events, event)
	}
	result.Results = events
	result.Stats.Return = int64(len(events))
	return result, nil
}

func SearchKey(client *redis.Client, args *models.Arguments) (models.Results, error) {
	return search(client, args, args.Page*args.Limit, args.Limit)
}
