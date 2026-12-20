// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package models

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// topLevelJSONKeys returns the keys of a JSON object in the order they were written.
func topLevelJSONKeys(t *testing.T, raw []byte) []string {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	require.NoError(t, err)
	require.Equal(t, json.Delim('{'), tok)
	keys := []string{}
	for dec.More() {
		tok, err = dec.Token()
		require.NoError(t, err)
		keys = append(keys, tok.(string))
		var skip json.RawMessage
		require.NoError(t, dec.Decode(&skip))
	}
	return keys
}

// The fork's expand results sit between time_entries_count and position in every task response, which the
// ETag of a task hashes as well.
func TestTask_ForkFieldsJSONPosition(t *testing.T) {
	count := int64(2)
	task := &Task{ID: 1, Title: "x", TimeEntriesCount: &count}
	task.CustomFields = []*TaskCustomFieldSummary{{CustomFieldID: 1, Type: CustomFieldTypeText, Value: "v"}}
	task.Status = &TaskStatusSummary{ID: 1, Title: "Todo", Category: WorkflowCategoryOpen}
	task.Approvals = &TaskApprovalsSummary{HasPending: true, PendingCount: 1}

	raw, err := json.Marshal(task)
	require.NoError(t, err)
	keys := topLevelJSONKeys(t, raw)

	index := map[string]int{}
	for i, k := range keys {
		index[k] = i
	}
	want := []string{"time_entries_count", "custom_fields", "status", "approvals", "position"}
	prev := ""
	for _, k := range want {
		require.Contains(t, index, k)
		if prev != "" {
			assert.Equal(t, index[prev]+1, index[k], "%s right after %s", k, prev)
		}
		prev = k
	}

	t.Run("omitted when not expanded", func(t *testing.T) {
		raw, err := json.Marshal(&Task{ID: 1})
		require.NoError(t, err)
		keys := topLevelJSONKeys(t, raw)
		assert.NotContains(t, keys, "custom_fields")
		assert.NotContains(t, keys, "status")
		assert.NotContains(t, keys, "approvals")
	})
}
