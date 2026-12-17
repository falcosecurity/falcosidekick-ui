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
	"fmt"
	"strings"

	"github.com/redis/go-redis/v9"
)

const (
	indexName         = "search-client-1"
	fieldRule         = "rule"
	fieldPriority     = "priority"
	fieldHostname     = "hostname"
	fieldSource       = "source"
	fieldTags         = "tags"
	fieldTimestamp    = "timestamp"
	fieldJSON         = "json"
	fieldOutput       = "output"
	fieldOutputFields = "outputfields"
)

func CreateIndex(client *redis.Client) error {
	ctx := context.Background()
	err := client.Do(ctx, "FT.INFO", indexName).Err()
	if err == nil {
		return nil
	}
	msg := strings.ToLower(err.Error())
	if !strings.Contains(msg, "unknown index name") && !strings.Contains(msg, "no such index") && !strings.Contains(msg, "index not found") {
		return fmt.Errorf("inspect search index %s: %w", indexName, err)
	}
	opts := &redis.FTCreateOptions{OnHash: true, Prefix: []interface{}{"event:"}}
	return client.FTCreate(ctx, indexName, opts,
		&redis.FieldSchema{FieldName: fieldOutput, FieldType: redis.SearchFieldTypeText},
		&redis.FieldSchema{FieldName: fieldRule, FieldType: redis.SearchFieldTypeText},
		&redis.FieldSchema{FieldName: fieldPriority, FieldType: redis.SearchFieldTypeText},
		&redis.FieldSchema{FieldName: fieldHostname, FieldType: redis.SearchFieldTypeText},
		&redis.FieldSchema{FieldName: fieldSource, FieldType: redis.SearchFieldTypeText},
		&redis.FieldSchema{FieldName: fieldTags, FieldType: redis.SearchFieldTypeText},
		&redis.FieldSchema{FieldName: fieldOutputFields, FieldType: redis.SearchFieldTypeText},
		&redis.FieldSchema{FieldName: fieldTimestamp, FieldType: redis.SearchFieldTypeNumeric},
		&redis.FieldSchema{FieldName: fieldJSON, FieldType: redis.SearchFieldTypeText},
	).Err()
}
