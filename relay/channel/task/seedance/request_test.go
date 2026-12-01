package seedance

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/config"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testContext(t *testing.T, payload string) (*gin.Context, *relaycommon.RelayInfo) {
	t.Helper()
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/videos", bytes.NewBufferString(payload))
	c.Request.Header.Set("Content-Type", "application/json")
	t.Cleanup(func() { common.CleanupBodyStorage(c) })
	info := &relaycommon.RelayInfo{OriginModelName: "public-video", ChannelMeta: &relaycommon.ChannelMeta{}, TaskRelayInfo: &relaycommon.TaskRelayInfo{}}
	info.UpstreamModelName = "upstream-model"
	info.PublicTaskID = "task_public"
	return c, info
}

func validatedBody(t *testing.T, payload string) (map[string]any, *TaskAdaptor, *gin.Context, *relaycommon.RelayInfo) {
	t.Helper()
	c, info := testContext(t, payload)
	adaptor := &TaskAdaptor{}
	require.Nil(t, adaptor.ValidateRequestAndSetAction(c, info))
	reader, err := adaptor.BuildRequestBody(c, info)
	require.NoError(t, err)
	data, err := io.ReadAll(reader)
	require.NoError(t, err)
	var body map[string]any
	require.NoError(t, common.Unmarshal(data, &body))
	return body, adaptor, c, info
}

func enableFixedPerCall(t *testing.T, modelName string) {
	t.Helper()
	manager, ok := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	require.True(t, ok)
	previousSkip, hadSkip := manager.SkipSeconds[modelName]
	manager.SkipSeconds[modelName] = true
	previousPrices := ratio_setting.ModelPrice2JSONString()
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{"`+modelName+`":0.5}`))
	t.Cleanup(func() {
		if hadSkip {
			manager.SkipSeconds[modelName] = previousSkip
		} else {
			delete(manager.SkipSeconds, modelName)
		}
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(previousPrices))
	})
}

func TestTextToVideoExactBody(t *testing.T) {
	body, adaptor, c, info := validatedBody(t, `{"model":"public-video","prompt":"  scene  ","seconds":8,"resolution":"720P","aspect_ratio":"16:9"}`)
	assert.Equal(t, map[string]any{
		"model":        "upstream-model",
		"prompt":       "scene",
		"seconds":      float64(8),
		"resolution":   "720p",
		"aspect_ratio": "16:9",
	}, body)
	assert.Equal(t, map[string]float64{"seconds": 8}, adaptor.EstimateBilling(c, info))
}

func TestStandardReferencesRolesAndOrder(t *testing.T) {
	body, _, _, _ := validatedBody(t, `{
		"model":"public-video","prompt":"图1 视频1 音频1","seconds":8,
		"image_url":"https://media.example.test/a.png",
		"reference_image_urls":["https://media.example.test/b.png"],
		"reference_videos":"https://media.example.test/c.mp4",
		"audio_urls":["https://media.example.test/d.mp3"]
	}`)
	assert.Equal(t, []any{
		map[string]any{"type": "image", "role": "reference_image", "source": "https://media.example.test/a.png"},
		map[string]any{"type": "image", "role": "reference_image", "source": "https://media.example.test/b.png"},
		map[string]any{"type": "video", "role": "reference_video", "source": "https://media.example.test/c.mp4"},
		map[string]any{"type": "audio", "role": "reference_audio", "source": "https://media.example.test/d.mp3"},
	}, body["references"])
}

func TestFirstFrameAndStartEndModes(t *testing.T) {
	body, _, _, _ := validatedBody(t, `{
		"model":"public-video","prompt":"start","seconds":8,
		"image_url":"https://media.example.test/start.png",
		"video_config":{"reference_mode":"start_frame"}
	}`)
	assert.Equal(t, []any{
		map[string]any{"type": "image", "role": "first_frame", "source": "https://media.example.test/start.png"},
	}, body["references"])

	body, _, _, _ = validatedBody(t, `{
		"model":"public-video","prompt":"transition","seconds":8,
		"image_url":"https://media.example.test/start.png",
		"reference_image_urls":["https://media.example.test/end.png"],
		"reference_mode":"start_end"
	}`)
	assert.Equal(t, []any{
		map[string]any{"type": "image", "role": "first_frame", "source": "https://media.example.test/start.png"},
		map[string]any{"type": "image", "role": "last_frame", "source": "https://media.example.test/end.png"},
	}, body["references"])
}

func TestFrameModeMapsToFirstAndLastFrames(t *testing.T) {
	body, _, _, _ := validatedBody(t, `{
		"model":"m","prompt":"p","seconds":8,
		"image_url":"https://media.example.test/start.png",
		"video_config":{"reference_mode":"frame"}
	}`)
	assert.Equal(t, []any{
		map[string]any{"type": "image", "role": "first_frame", "source": "https://media.example.test/start.png"},
	}, body["references"])

	body, _, _, _ = validatedBody(t, `{
		"model":"m","prompt":"p","seconds":8,
		"reference_image_urls":["https://media.example.test/start.png","https://media.example.test/end.png"],
		"reference_mode":"frame"
	}`)
	assert.Equal(t, []any{
		map[string]any{"type": "image", "role": "first_frame", "source": "https://media.example.test/start.png"},
		map[string]any{"type": "image", "role": "last_frame", "source": "https://media.example.test/end.png"},
	}, body["references"])
}

func TestFrameModeValidation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		payload string
	}{
		{"start_frame with two images", `{"model":"m","prompt":"p","seconds":8,"reference_image_urls":["https://a.test/1.png","https://a.test/2.png"],"reference_mode":"start_frame"}`},
		{"start_end with video", `{"model":"m","prompt":"p","seconds":8,"reference_image_urls":["https://a.test/1.png","https://a.test/2.png"],"reference_video":"https://a.test/v.mp4","reference_mode":"start_end"}`},
		{"frame with three images", `{"model":"m","prompt":"p","seconds":8,"reference_image_urls":["https://a.test/1.png","https://a.test/2.png","https://a.test/3.png"],"reference_mode":"frame"}`},
		{"frame with video", `{"model":"m","prompt":"p","seconds":8,"image_url":"https://a.test/1.png","reference_video":"https://a.test/v.mp4","reference_mode":"frame"}`},
		{"unknown mode", `{"model":"m","prompt":"p","seconds":8,"reference_mode":"triple"}`},
		{"conflicting mode aliases", `{"model":"m","prompt":"p","seconds":8,"reference_mode":"start_frame","video_config":{"reference_mode":"start_end"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, info := testContext(t, tc.payload)
			taskErr := (&TaskAdaptor{}).ValidateRequestAndSetAction(c, info)
			require.NotNil(t, taskErr)
			assert.Equal(t, http.StatusBadRequest, taskErr.StatusCode)
		})
	}
}

func TestExplicitFalseBooleansArePreserved(t *testing.T) {
	body, _, _, _ := validatedBody(t, `{"model":"m","prompt":"p","seconds":8,"draft":false,"asset_review":false}`)
	value, exists := body["draft"]
	assert.True(t, exists)
	assert.Equal(t, false, value)
	value, exists = body["asset_review"]
	assert.True(t, exists)
	assert.Equal(t, false, value)
}

func TestDurationAliasesAndConflicts(t *testing.T) {
	body, _, _, _ := validatedBody(t, `{"model":"m","prompt":"p","seconds":"8","duration":8,"duration_seconds":"8"}`)
	assert.Equal(t, float64(8), body["seconds"])

	for _, payload := range []string{
		`{"model":"m","prompt":"p","seconds":8,"duration":9}`,
		`{"model":"m","prompt":"p"}`,
		`{"model":"m","prompt":"p","seconds":0}`,
		`{"model":"m","prompt":"p","seconds":3601}`,
		`{"model":"m","prompt":"p","seconds":-1}`,
	} {
		c, info := testContext(t, payload)
		taskErr := (&TaskAdaptor{}).ValidateRequestAndSetAction(c, info)
		require.NotNil(t, taskErr, payload)
		assert.Equal(t, "invalid_duration", taskErr.Code)
	}
}

func TestNormalGenerationRequiresDurationEvenWithFixedPricing(t *testing.T) {
	enableFixedPerCall(t, "public-video")
	c, info := testContext(t, `{"model":"m","prompt":"p"}`)
	taskErr := (&TaskAdaptor{}).ValidateRequestAndSetAction(c, info)
	require.NotNil(t, taskErr)
	assert.Equal(t, "invalid_duration", taskErr.Code)
}

func TestAspectRatioConflict(t *testing.T) {
	c, info := testContext(t, `{"model":"m","prompt":"p","seconds":8,"aspect_ratio":"16:9","ratio":"9:16"}`)
	taskErr := (&TaskAdaptor{}).ValidateRequestAndSetAction(c, info)
	require.NotNil(t, taskErr)
	assert.Equal(t, "invalid_aspect_ratio", taskErr.Code)
}

func TestStructuredReferencesPreserveUnknownFields(t *testing.T) {
	body, _, _, _ := validatedBody(t, `{
		"model":"m","prompt":"p","seconds":8,
		"references":[
			{"type":"image","role":"reference_image","source":"https://a.test/1.png","future_field":"keep"},
			{"type":"video","role":"reference_video","source":"asset://asset_123"}
		]
	}`)
	references, ok := body["references"].([]any)
	require.True(t, ok)
	require.Len(t, references, 2)
	first, ok := references[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "keep", first["future_field"])
}

func TestStringReferenceAliasBecomesImage(t *testing.T) {
	body, _, _, _ := validatedBody(t, `{"model":"m","prompt":"p","seconds":8,"references":["https://a.test/1.png"]}`)
	assert.Equal(t, []any{
		map[string]any{"type": "image", "role": "reference_image", "source": "https://a.test/1.png"},
	}, body["references"])
}

func TestContentPassthrough(t *testing.T) {
	content := []any{
		map[string]any{"type": "text", "text": "edit scene"},
		map[string]any{"type": "video_url", "video_url": map[string]any{"url": "https://a.test/in.mp4"}, "role": "reference_video"},
	}
	payload, err := common.Marshal(map[string]any{
		"model": "m", "seconds": 8, "content": content, "omni_reference_task_type": "extend",
		"aspect_ratio": "adaptive", "resolution": "720p",
	})
	require.NoError(t, err)
	body, _, _, _ := validatedBody(t, string(payload))
	assert.Equal(t, content, body["content"])
	assert.Equal(t, "extend", body["omni_reference_task_type"])
}

func TestReferenceFormatConflicts(t *testing.T) {
	for name, payload := range map[string]string{
		"content and prompt":        `{"model":"m","prompt":"p","seconds":8,"content":[{"type":"text","text":"x"}]}`,
		"content and references":    `{"model":"m","seconds":8,"content":[{"type":"text","text":"x"}],"references":[{"type":"image","source":"https://a.test/1.png"}]}`,
		"references and image_url":  `{"model":"m","prompt":"p","seconds":8,"image_url":"https://a.test/1.png","references":[{"type":"image","source":"https://a.test/2.png"}]}`,
		"content and frame mode":    `{"model":"m","seconds":8,"content":[{"type":"text","text":"x"}],"reference_mode":"start_end"}`,
		"references and frame mode": `{"model":"m","prompt":"p","seconds":8,"references":[{"type":"image","source":"https://a.test/1.png"}],"reference_mode":"frame"}`,
	} {
		t.Run(name, func(t *testing.T) {
			c, info := testContext(t, payload)
			taskErr := (&TaskAdaptor{}).ValidateRequestAndSetAction(c, info)
			require.NotNil(t, taskErr)
			assert.Equal(t, http.StatusBadRequest, taskErr.StatusCode)
		})
	}
}

func TestReferenceSourceSecurity(t *testing.T) {
	for _, payload := range []string{
		`{"model":"m","prompt":"p","seconds":8,"image_url":"http://a.test/1.png"}`,
		`{"model":"m","prompt":"p","seconds":8,"image_url":"https://127.0.0.1/1.png"}`,
		`{"model":"m","prompt":"p","seconds":8,"image_url":"https://127.0.0.1./1.png"}`,
		`{"model":"m","prompt":"p","seconds":8,"image_url":"https://localhost./1.png"}`,
		`{"model":"m","prompt":"p","seconds":8,"image_url":"https://localhost../1.png"}`,
		`{"model":"m","prompt":"p","seconds":8,"image_url":"https://2130706433/1.png"}`,
		`{"model":"m","prompt":"p","seconds":8,"image_url":"https://user:pass@a.test/1.png"}`,
		`{"model":"m","prompt":"p","seconds":8,"image_url":"data:image/png;base64,AAAA"}`,
		`{"model":"m","prompt":"p","seconds":8,"image_url":"asset://"}`,
	} {
		c, info := testContext(t, payload)
		taskErr := (&TaskAdaptor{}).ValidateRequestAndSetAction(c, info)
		require.NotNil(t, taskErr, payload)
		assert.Equal(t, "invalid_reference_url", taskErr.Code)
	}

	body, _, _, _ := validatedBody(t, `{"model":"m","prompt":"p","seconds":8,"image_url":"asset://asset_123"}`)
	assert.Equal(t, "asset://asset_123", body["references"].([]any)[0].(map[string]any)["source"])
}

func TestSizeAliasMapsToAspectRatioOrResolution(t *testing.T) {
	body, _, _, _ := validatedBody(t, `{"model":"m","prompt":"p","seconds":8,"size":"1280x720"}`)
	assert.Equal(t, "16:9", body["aspect_ratio"])
	assert.NotContains(t, body, "size")

	body, _, _, _ = validatedBody(t, `{"model":"m","prompt":"p","seconds":8,"size":"1920x1080","aspect_ratio":"16:9"}`)
	assert.Equal(t, "16:9", body["aspect_ratio"])

	body, _, _, _ = validatedBody(t, `{"model":"m","prompt":"p","seconds":8,"size":"720p"}`)
	assert.Equal(t, "720p", body["resolution"])

	body, _, _, _ = validatedBody(t, `{"model":"m","prompt":"p","seconds":8,"size":"720p","resolution":"720p"}`)
	assert.Equal(t, "720p", body["resolution"])

	for name, payload := range map[string]string{
		"size and ratio conflict":      `{"model":"m","prompt":"p","seconds":8,"size":"1280x720","aspect_ratio":"9:16"}`,
		"size and resolution conflict": `{"model":"m","prompt":"p","seconds":8,"size":"720p","resolution":"1080p"}`,
		"unknown size":                 `{"model":"m","prompt":"p","seconds":8,"size":"wide"}`,
		"zero pixel size":              `{"model":"m","prompt":"p","seconds":8,"size":"0x720"}`,
	} {
		t.Run(name, func(t *testing.T) {
			c, info := testContext(t, payload)
			taskErr := (&TaskAdaptor{}).ValidateRequestAndSetAction(c, info)
			require.NotNil(t, taskErr)
			assert.Equal(t, http.StatusBadRequest, taskErr.StatusCode)
		})
	}
}

func TestDocumentedOptionalFieldsAndCallback(t *testing.T) {
	body, _, _, _ := validatedBody(t, `{"model":"m","prompt":"p","seconds":8,"generate_audio":false,"return_last_frame":false}`)
	assert.Equal(t, false, body["generate_audio"])
	assert.Equal(t, false, body["return_last_frame"])

	c, info := testContext(t, `{"model":"m","prompt":"p","seconds":8,"callback_url":"https://callback.example.test/done"}`)
	taskErr := (&TaskAdaptor{}).ValidateRequestAndSetAction(c, info)
	require.NotNil(t, taskErr)
	assert.Equal(t, "unsupported_callback_url", taskErr.Code)
}

func TestResultURLHostHardening(t *testing.T) {
	for _, value := range []string{
		"https://localhost./x.mp4",
		"https://127.0.0.1./x.mp4",
		"https://2130706433/x.mp4",
		"https://0x7f000001/x.mp4",
	} {
		assert.False(t, validResultURL(value), value)
	}
	assert.True(t, validResultURL("https://cdn.example.test/x.mp4"))
}

func TestEditAndDraftTaskRequireFixedPricing(t *testing.T) {
	edit := `{"model":"m","prompt":"p","seconds":-1,"aspect_ratio":"adaptive","omni_reference_task_type":"edit","reference_video":"https://a.test/in.mp4"}`
	c, info := testContext(t, edit)
	taskErr := (&TaskAdaptor{}).ValidateRequestAndSetAction(c, info)
	require.NotNil(t, taskErr)
	assert.Equal(t, "invalid_duration", taskErr.Code)

	draft := `{"model":"m","resolution":"1080p","content":[{"type":"draft_task","draft_task":{"id":"task_abc"}}]}`
	c, info = testContext(t, draft)
	taskErr = (&TaskAdaptor{}).ValidateRequestAndSetAction(c, info)
	require.NotNil(t, taskErr)
	assert.Equal(t, "invalid_duration", taskErr.Code)

	enableFixedPerCall(t, "public-video")
	c, info = testContext(t, edit)
	adaptor := &TaskAdaptor{}
	require.Nil(t, adaptor.ValidateRequestAndSetAction(c, info))
	reader, err := adaptor.BuildRequestBody(c, info)
	require.NoError(t, err)
	data, err := io.ReadAll(reader)
	require.NoError(t, err)
	var body map[string]any
	require.NoError(t, common.Unmarshal(data, &body))
	assert.Equal(t, float64(-1), body["seconds"])
	assert.Equal(t, "adaptive", body["aspect_ratio"])
	assert.Nil(t, adaptor.EstimateBilling(c, info))
}

func TestEditRequiresVideoAndAdaptiveRatio(t *testing.T) {
	enableFixedPerCall(t, "public-video")
	for name, payload := range map[string]string{
		"missing video":   `{"model":"m","prompt":"p","seconds":-1,"aspect_ratio":"adaptive","omni_reference_task_type":"edit","image_url":"https://a.test/1.png"}`,
		"wrong ratio":     `{"model":"m","prompt":"p","seconds":-1,"aspect_ratio":"16:9","omni_reference_task_type":"edit","reference_video":"https://a.test/in.mp4"}`,
		"missing seconds": `{"model":"m","prompt":"p","aspect_ratio":"adaptive","omni_reference_task_type":"edit","reference_video":"https://a.test/in.mp4"}`,
	} {
		t.Run(name, func(t *testing.T) {
			c, info := testContext(t, payload)
			taskErr := (&TaskAdaptor{}).ValidateRequestAndSetAction(c, info)
			require.NotNil(t, taskErr)
			assert.Equal(t, http.StatusBadRequest, taskErr.StatusCode)
		})
	}
}

func TestExtendRequiresExplicitPositiveDuration(t *testing.T) {
	enableFixedPerCall(t, "public-video")
	for name, payload := range map[string]string{
		"missing duration": `{"model":"m","prompt":"p","omni_reference_task_type":"extend","aspect_ratio":"adaptive","reference_video":"https://a.test/in.mp4"}`,
		"zero duration":    `{"model":"m","prompt":"p","seconds":0,"omni_reference_task_type":"extend","aspect_ratio":"adaptive","reference_video":"https://a.test/in.mp4"}`,
	} {
		t.Run(name, func(t *testing.T) {
			c, info := testContext(t, payload)
			taskErr := (&TaskAdaptor{}).ValidateRequestAndSetAction(c, info)
			require.NotNil(t, taskErr)
			assert.Equal(t, "invalid_duration", taskErr.Code)
		})
	}
}

func TestDraftTaskRejectsExplicitDurationAndAllowsFixedPerCall(t *testing.T) {
	enableFixedPerCall(t, "public-video")

	withSeconds := `{"model":"m","seconds":8,"resolution":"1080p","content":[{"type":"draft_task","draft_task":{"id":"task_abc"}}]}`
	c, info := testContext(t, withSeconds)
	taskErr := (&TaskAdaptor{}).ValidateRequestAndSetAction(c, info)
	require.NotNil(t, taskErr)
	assert.Equal(t, "invalid_duration", taskErr.Code)

	body, adaptor, c, info := validatedBody(t, `{"model":"m","resolution":"1080p","content":[{"type":"draft_task","draft_task":{"id":"task_abc"}}]}`)
	_, hasSeconds := body["seconds"]
	assert.False(t, hasSeconds)
	assert.Nil(t, adaptor.EstimateBilling(c, info))
}
