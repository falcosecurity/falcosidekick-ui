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
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/falcosecurity/falcosidekick-ui/internal/models"
	"github.com/falcosecurity/falcosidekick-ui/internal/utils"
	"github.com/redis/go-redis/v9"
)

func CountKey(client *redis.Client, args *models.Arguments) (models.Results, error) {
	result, err := client.FTSearchWithArgs(context.Background(), indexName, newQuery(args), &redis.FTSearchOptions{CountOnly: true}).Result()
	if err != nil {
		return models.Results{}, err
	}

	return models.Results{
		Stats: models.Statistics{
			All: int64(result.Total),
		},
	}, nil
}

func CountKeyBy(client *redis.Client, args *models.Arguments) (models.Results, error) {
	if (args.GroupBy != "priority" && args.GroupBy != "rule" && args.GroupBy != "source" && args.GroupBy != "tags" && args.GroupBy != "hostname") || args.GroupBy == "" {
		return models.Results{}, errors.New("wrong Group By field")
	}
	results, err := client.NewAggregateBuilder(context.Background(), indexName, newQuery(args)).
		GroupBy("@"+args.GroupBy).
		ReduceAs(redis.SearchCount, "count").
		Run()
	if err != nil {
		return models.Results{}, err
	}

	ag := make(models.Aggregation)
	var all int64
	for _, row := range results.Rows {
		key, ok := row.Fields[args.GroupBy].(string)
		if !ok || key == "" {
			continue
		}
		count, err := strconv.ParseInt(fmt.Sprint(row.Fields["count"]), 10, 64)
		if err != nil {
			return models.Results{}, fmt.Errorf("invalid count for %s: %w", args.GroupBy, err)
		}
		for _, j := range strings.Split(key, ",") {
			ag[utils.UnEscape(j)] += count
			all += count
		}
	}

	return models.Results{
		Stats: models.Statistics{
			All:      all,
			Distinct: int64(len(ag)),
		},
		Results: ag,
	}, nil
}
