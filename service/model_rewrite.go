package service

import (
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/setting/model_rewrite_setting"
	"github.com/gin-gonic/gin"
)

// RewriteResponseModelOrOriginal replaces model/modelVersion fields in a
// response payload when the administrator configured a response model override
// for the original requested model. It returns the original bytes on any
// parse or lookup miss so response delivery is never blocked by the rewrite.
func RewriteResponseModelOrOriginal(c *gin.Context, body []byte) []byte {
	if c == nil || len(body) == 0 {
		return body
	}
	requestedModel := common.GetContextKeyString(c, constant.ContextKeyOriginalModel)
	if requestedModel == "" {
		return body
	}
	target := model_rewrite_setting.GetResponseModel(requestedModel)
	if target == "" {
		return body
	}
	var payload any
	if err := common.Unmarshal(body, &payload); err != nil {
		return body
	}
	if !replaceResponseModelFields(payload, target) {
		return body
	}
	rewritten, err := common.Marshal(payload)
	if err != nil {
		return body
	}
	return rewritten
}

func replaceResponseModelFields(value any, target string) bool {
	changed := false
	switch current := value.(type) {
	case map[string]any:
		for key, item := range current {
			if key == "model" || key == "modelVersion" {
				if name, ok := item.(string); ok && name != "" && name != target {
					current[key] = target
					changed = true
				}
				continue
			}
			if replaceResponseModelFields(item, target) {
				changed = true
			}
		}
	case []any:
		for _, item := range current {
			if replaceResponseModelFields(item, target) {
				changed = true
			}
		}
	}
	return changed
}
