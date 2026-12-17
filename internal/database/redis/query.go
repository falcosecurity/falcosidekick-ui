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
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/falcosecurity/falcosidekick-ui/internal/models"
	"github.com/falcosecurity/falcosidekick-ui/internal/utils"
)

// RediSearch 2.2 only supports prefix wildcards. Retry without the leading
// wildcard when its parser rejects the start of a free-text filter.
func runQuery[T any](args *models.Arguments, run func(string) (T, error)) (T, error) {
	query := newQuery(args)
	result, err := run(query)
	if args.Filter != "" && err != nil && strings.HasPrefix(err.Error(), "Syntax error at offset 1 near ") {
		return run(strings.TrimPrefix(query, "*"))
	}
	return result, err
}

func newQuery(args *models.Arguments) string {
	var filter, priority, rule, source, hostname, tags, since string
	if args.Filter != "" {
		filter = "*" + utils.Escape(args.Filter) + "* "
	}
	if args.Priority != "" {
		p := strings.Split(args.Priority, ",")
		for i, j := range p {
			p[i] = fmt.Sprintf("@priority:%v", j)
		}
		priority = fmt.Sprintf("(%v) ", strings.Join(p, " | "))
	}
	if args.Rule != "" {
		r := strings.Split(args.Rule, ",")
		for i, j := range r {
			// Rule names are indexed as unescaped TEXT. Match its token
			// boundaries without interpreting punctuation as query operators.
			terms := strings.FieldsFunc(j, func(ch rune) bool {
				return ch != '_' && (unicode.IsSpace(ch) || unicode.IsPunct(ch) || unicode.IsSymbol(ch))
			})
			r[i] = fmt.Sprintf("@rule:(%s)", strings.Join(terms, " "))
		}
		rule = fmt.Sprintf("(%v) ", strings.Join(r, " | "))
	}
	if args.Source != "" {
		r := strings.Split(args.Source, ",")
		for i, j := range r {
			r[i] = fmt.Sprintf("@source:%v", j)
		}
		source = fmt.Sprintf("(%v) ", strings.Join(r, " | "))
	}
	if args.Hostname != "" {
		r := strings.Split(utils.Escape(args.Hostname), ",")
		for i, j := range r {
			r[i] = fmt.Sprintf("@hostname:%v", j)
		}
		hostname = fmt.Sprintf("(%v) ", strings.Join(r, " | "))
	}
	if args.Tags != "" {
		r := strings.Split(utils.Escape(args.Tags), ",")
		for i, j := range r {
			r[i] = fmt.Sprintf("@tags:%v", j)
		}
		tags = fmt.Sprintf("(%v) ", strings.Join(r, " | "))
	}
	var s int64
	if t := int64(utils.ConvertToSeconds(args.Since)); t != 0 {
		s = time.Now().UTC().Add(-1 * time.Duration(t) * time.Second).UnixMicro()
	}
	since = fmt.Sprintf("@timestamp:[%v inf]", s)

	return fmt.Sprintf("%v%v%v%v%v%v%v", filter, priority, rule, source, hostname, tags, since)
}
