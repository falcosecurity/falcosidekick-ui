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

	"github.com/falcosecurity/falcosidekick-ui/internal/utils"
	"github.com/redis/go-redis/v9"
)

const indexName = "search-client-1"

func CreateIndex(client *redis.Client) {
	ctx := context.Background()
	if client.Do(ctx, "FT.INFO", indexName).Err() == nil {
		return
	}
	opts := &redis.FTCreateOptions{OnHash: true, Prefix: []interface{}{"event:"}}
	err := client.FTCreate(ctx, indexName, opts,
		&redis.FieldSchema{FieldName: "output", FieldType: redis.SearchFieldTypeText},
		&redis.FieldSchema{FieldName: "rule", FieldType: redis.SearchFieldTypeText},
		&redis.FieldSchema{FieldName: "priority", FieldType: redis.SearchFieldTypeText},
		&redis.FieldSchema{FieldName: "hostname", FieldType: redis.SearchFieldTypeText},
		&redis.FieldSchema{FieldName: "source", FieldType: redis.SearchFieldTypeText},
		&redis.FieldSchema{FieldName: "tags", FieldType: redis.SearchFieldTypeText},
		&redis.FieldSchema{FieldName: "outputfields", FieldType: redis.SearchFieldTypeText},
		&redis.FieldSchema{FieldName: "timestamp", FieldType: redis.SearchFieldTypeNumeric},
		&redis.FieldSchema{FieldName: "json", FieldType: redis.SearchFieldTypeText},
	).Err()
	utils.CheckErr(err)
}
