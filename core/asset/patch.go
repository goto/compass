package asset

import (
	"github.com/goto/compass/core/user"
	"github.com/goto/compass/pkg/mergemap"
)

const (
	dataFieldLabels          = "labels"
	dataFieldPartitionDetail = "partition_detail"
)

func (a *Asset) CopyForPatch() Asset {
	cp := *a
	cp.Data = deepCopyMap(a.Data)

	return cp
}

func deepCopyMap(m map[string]interface{}) map[string]interface{} {
	if m == nil {
		return nil
	}

	cp := make(map[string]interface{}, len(m))
	for key, value := range m {
		cp[key] = deepCopyValue(value)
	}

	return cp
}

func deepCopyValue(value interface{}) interface{} {
	switch v := value.(type) {
	case map[string]interface{}:
		return deepCopyMap(v)
	case []interface{}:
		cp := make([]interface{}, len(v))
		for i, item := range v {
			cp[i] = deepCopyValue(item)
		}
		return cp
	default:
		return value
	}
}

// patch appends asset with data from map. It mutates the asset itself.
func patchAsset(a *Asset, patchData map[string]interface{}) {
	a.URN = patchString("urn", patchData, a.URN)
	a.Type = Type(patchString("type", patchData, a.Type.String()))
	a.Service = patchString("service", patchData, a.Service)
	a.Name = patchString("name", patchData, a.Name)
	a.Description = patchString("description", patchData, a.Description)
	a.URL = patchString("url", patchData, a.URL)
	a.UpdatedBy.ID = patchString("updated_by", patchData, a.UpdatedBy.ID)

	labels, exists := patchData["labels"]
	if exists {
		a.Labels = buildLabels(labels)
	}
	owners, exists := patchData["owners"]
	if exists {
		a.Owners = buildOwners(owners)
	}
	data, exists := patchData["data"]
	if exists {
		patchAssetData(a, data)
	}
}

// buildLabels builds labels from interface{}
func buildLabels(data interface{}) map[string]string {
	var labels map[string]string
	switch d := data.(type) {
	case map[string]interface{}:
		labels = map[string]string{}
		for key, value := range d {
			s, ok := value.(string)
			if !ok {
				continue
			}
			labels[key] = s
		}

	case map[string]string:
		labels = d
	}

	return labels
}

// buildOwners builds owners from interface{}
func buildOwners(data interface{}) []user.User {
	buildOwner := func(data map[string]interface{}) user.User {
		return user.User{
			ID:       getString("id", data),
			Email:    getString("email", data),
			Provider: getString("provider", data),
		}
	}

	var owners []user.User
	switch d := data.(type) {
	case []interface{}:
		for _, value := range d {
			mapValue, ok := value.(map[string]interface{})
			if !ok {
				continue
			}
			owners = append(owners, buildOwner(mapValue))
		}
	case []map[string]interface{}:
		for _, value := range d {
			owners = append(owners, buildOwner(value))
		}
	case []user.User:
		owners = d
	}

	return owners
}

// patchAssetData patches asset's data using map
func patchAssetData(a *Asset, data interface{}) {
	if data == nil {
		return
	}
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return
	}

	if a.Data == nil {
		a.Data = dataMap
		return
	}

	patchReplaceableDataMapFields(a.Data, dataMap)
	patchMergeDataLabels(a.Data, dataMap)

	// Configure array merge behavior for data.columns
	arrayMergeConfig := map[string]string{
		"columns": "name",
	}

	a.Data = mergemap.Merge(a.Data, dataMap, arrayMergeConfig)
}

// patchMergeDataLabels deep-merges patch data.labels into dst so parent keys and
// derived labels from different jobs can coexist (src wins on key conflicts).
func patchMergeDataLabels(dst, patch map[string]interface{}) {
	patchVal, ok := patch[dataFieldLabels]
	if !ok {
		return
	}
	delete(patch, dataFieldLabels)

	if patchVal == nil || isEmptyStringMap(patchVal) {
		dst[dataFieldLabels] = nil
		return
	}

	patchMap, ok := patchVal.(map[string]interface{})
	if !ok {
		return
	}

	existing, existingOk := dst[dataFieldLabels].(map[string]interface{})
	if !existingOk || existing == nil {
		dst[dataFieldLabels] = deepCopyValue(patchMap)
		return
	}

	dst[dataFieldLabels] = mergemap.Merge(existing, deepCopyMap(patchMap), nil)
}

func patchReplaceableDataMapFields(dst, patch map[string]interface{}) {
	for _, key := range []string{dataFieldPartitionDetail} {
		val, ok := patch[key]
		if !ok {
			continue
		}

		if val == nil || isEmptyStringMap(val) {
			dst[key] = nil
		} else {
			dst[key] = deepCopyValue(val)
		}

		delete(patch, key)
	}
}

func isEmptyStringMap(v interface{}) bool {
	switch m := v.(type) {
	case map[string]interface{}:
		return len(m) == 0
	default:
		return false
	}
}

func patchString(key string, data map[string]interface{}, defaultVal string) string {
	_, exists := data[key]
	if !exists {
		return defaultVal
	}

	return getString(key, data)
}

func getString(key string, data map[string]interface{}) string {
	val, exists := data[key]
	if !exists {
		return ""
	}
	stringVal, ok := val.(string)
	if !ok {
		return ""
	}

	return stringVal
}
