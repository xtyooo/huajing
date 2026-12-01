package seedance

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/relay/channel/task/taskcommon"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
)

const (
	maxPromptRunes = 12000
	maxTaskBytes   = 1 << 20
)

type flexibleInt int

func (n *flexibleInt) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	if raw == "" || raw == "null" {
		return nil
	}
	if strings.HasPrefix(raw, `"`) {
		var text string
		if err := common.Unmarshal(data, &text); err != nil {
			return err
		}
		raw = strings.TrimSpace(text)
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fmt.Errorf("must be an integer")
	}
	*n = flexibleInt(value)
	return nil
}

type standardRequest struct {
	Model           string                  `json:"model"`
	Prompt          string                  `json:"prompt"`
	Seconds         *flexibleInt            `json:"seconds,omitempty"`
	Duration        *flexibleInt            `json:"duration,omitempty"`
	DurationSeconds *flexibleInt            `json:"duration_seconds,omitempty"`
	Resolution      string                  `json:"resolution,omitempty"`
	AspectRatio     string                  `json:"aspect_ratio,omitempty"`
	Ratio           string                  `json:"ratio,omitempty"`
	Size            string                  `json:"size,omitempty"`
	Image           string                  `json:"image,omitempty"`
	ImageURL        string                  `json:"image_url,omitempty"`
	InputReference  string                  `json:"input_reference,omitempty"`
	Images          taskcommon.MediaURLList `json:"images,omitempty"`
	ImageURLs       taskcommon.MediaURLList `json:"image_urls,omitempty"`
	ReferenceImages taskcommon.MediaURLList `json:"reference_images,omitempty"`
	ReferenceImage  taskcommon.MediaURLList `json:"reference_image_urls,omitempty"`
	ImageRefs       taskcommon.MediaURLList `json:"image_refs,omitempty"`
	ReferenceURLs   taskcommon.MediaURLList `json:"reference_urls,omitempty"`

	Video           string                  `json:"video,omitempty"`
	VideoURL        string                  `json:"video_url,omitempty"`
	ReferenceVideo  string                  `json:"reference_video,omitempty"`
	ReferenceVideos taskcommon.MediaURLList `json:"reference_videos,omitempty"`
	Videos          taskcommon.MediaURLList `json:"videos,omitempty"`
	VideoURLs       taskcommon.MediaURLList `json:"video_urls,omitempty"`
	VideoRefs       taskcommon.MediaURLList `json:"video_refs,omitempty"`

	Audio           string                  `json:"audio,omitempty"`
	AudioURL        string                  `json:"audio_url,omitempty"`
	AudioURLs       taskcommon.MediaURLList `json:"audio_urls,omitempty"`
	ReferenceAudios taskcommon.MediaURLList `json:"reference_audios,omitempty"`
	Audios          taskcommon.MediaURLList `json:"audios,omitempty"`
	AudioRefs       taskcommon.MediaURLList `json:"audio_refs,omitempty"`

	ReferenceMode string `json:"reference_mode,omitempty"`
	VideoConfig   struct {
		ReferenceMode string `json:"reference_mode,omitempty"`
	} `json:"video_config,omitempty"`

	References json.RawMessage `json:"references,omitempty"`
	Content    json.RawMessage `json:"content,omitempty"`

	OmniReferenceTaskType string `json:"omni_reference_task_type,omitempty"`
	Draft                 *bool  `json:"draft,omitempty"`
	AssetReview           *bool  `json:"asset_review,omitempty"`
	GenerateAudio         *bool  `json:"generate_audio,omitempty"`
	ReturnLastFrame       *bool  `json:"return_last_frame,omitempty"`
	CallbackURL           string `json:"callback_url,omitempty"`
}

type referenceItem struct {
	Type   string `json:"type"`
	Role   string `json:"role,omitempty"`
	Source string `json:"source,omitempty"`
}

type upstreamRequest struct {
	Model                 string          `json:"model"`
	Prompt                string          `json:"prompt,omitempty"`
	Seconds               *int            `json:"seconds,omitempty"`
	Resolution            string          `json:"resolution,omitempty"`
	AspectRatio           string          `json:"aspect_ratio,omitempty"`
	References            json.RawMessage `json:"references,omitempty"`
	Content               json.RawMessage `json:"content,omitempty"`
	OmniReferenceTaskType string          `json:"omni_reference_task_type,omitempty"`
	Draft                 *bool           `json:"draft,omitempty"`
	AssetReview           *bool           `json:"asset_review,omitempty"`
	GenerateAudio         *bool           `json:"generate_audio,omitempty"`
	ReturnLastFrame       *bool           `json:"return_last_frame,omitempty"`
}

type validatedRequest struct {
	model           string
	prompt          string
	duration        int
	resolution      string
	aspectRatio     string
	references      json.RawMessage
	content         json.RawMessage
	omniType        string
	draft           *bool
	assetReview     *bool
	generateAudio   *bool
	returnLastFrame *bool
	price           float64
	priceEnabled    bool
}

func readRequest(c *gin.Context, info *relaycommon.RelayInfo) (*validatedRequest, *dto.TaskError) {
	var request standardRequest
	if err := common.UnmarshalBodyReusable(c, &request); err != nil {
		return nil, service.TaskErrorWrapperLocal(err, "invalid_json", http.StatusBadRequest)
	}
	modelName := strings.TrimSpace(request.Model)
	if modelName == "" {
		return nil, invalid("missing_model", "model is required")
	}
	if strings.TrimSpace(request.CallbackURL) != "" {
		return nil, invalid("unsupported_callback_url", "callback_url is not supported; poll GET /v1/videos/{id} instead")
	}

	images := collectReferences(request.ImageURL, request.Image, request.InputReference)
	images = appendReferences(images, request.ReferenceImage)
	images = appendReferences(images, request.ReferenceImages)
	images = appendReferences(images, request.Images)
	images = appendReferences(images, request.ImageURLs)
	images = appendReferences(images, request.ImageRefs)
	images = appendReferences(images, request.ReferenceURLs)
	videos := collectReferences(request.VideoURL, request.Video, request.ReferenceVideo)
	videos = appendReferences(videos, request.ReferenceVideos)
	videos = appendReferences(videos, request.Videos)
	videos = appendReferences(videos, request.VideoURLs)
	videos = appendReferences(videos, request.VideoRefs)
	audios := collectReferences(request.AudioURL, request.Audio)
	audios = appendReferences(audios, request.AudioURLs)
	audios = appendReferences(audios, request.ReferenceAudios)
	audios = appendReferences(audios, request.Audios)
	audios = appendReferences(audios, request.AudioRefs)

	hasStandardMedia := len(images)+len(videos)+len(audios) > 0
	rawReferences := present(request.References)
	rawContent := present(request.Content)
	if rawReferences && rawContent {
		return nil, invalid("conflicting_reference_formats", "references and content cannot be combined")
	}
	if (rawReferences || rawContent) && hasStandardMedia {
		return nil, invalid("conflicting_reference_formats", "structured references/content cannot be combined with standard media fields")
	}
	if rawReferences {
		aliases, structured, err := classifyReferences(request.References)
		if err != nil {
			return nil, invalid("invalid_references", err.Error())
		}
		if len(aliases) > 0 {
			images = append(images, aliases...)
			hasStandardMedia = true
			rawReferences = false
		} else {
			request.References = structured
		}
	}
	if rawContent {
		if strings.TrimSpace(request.Prompt) != "" {
			return nil, invalid("conflicting_prompt", "prompt cannot be combined with content; put the text item in content")
		}
		if err := validateContent(request.Content); err != nil {
			return nil, invalid("invalid_content", err.Error())
		}
	}

	prompt := strings.TrimSpace(request.Prompt)
	if !rawContent {
		if prompt == "" {
			return nil, invalid("invalid_prompt", "prompt is required")
		}
		if utf8.RuneCountInString(prompt) > maxPromptRunes {
			return nil, invalid("invalid_prompt", fmt.Sprintf("prompt must not exceed %d Unicode characters", maxPromptRunes))
		}
	}

	duration, durationSet, err := readDuration(request.Seconds, request.Duration, request.DurationSeconds)
	if err != nil {
		return nil, invalid("invalid_duration", err.Error())
	}
	omniType := strings.ToLower(strings.TrimSpace(request.OmniReferenceTaskType))
	switch omniType {
	case "", "auto", "reference", "edit", "extend":
	default:
		return nil, invalid("invalid_omni_reference_task_type", "omni_reference_task_type must be auto, reference, edit or extend")
	}
	mode := strings.ToLower(strings.TrimSpace(request.VideoConfig.ReferenceMode))
	if mode == "" {
		mode = strings.ToLower(strings.TrimSpace(request.ReferenceMode))
	} else if alias := strings.ToLower(strings.TrimSpace(request.ReferenceMode)); alias != "" && alias != mode {
		return nil, invalid("invalid_reference_mode", "video_config.reference_mode and reference_mode conflict")
	}
	switch mode {
	case "", "auto", "image", "frame", "start_frame", "start_end":
	default:
		return nil, invalid("invalid_reference_mode", "unsupported reference_mode")
	}
	if (rawReferences || rawContent) && (mode == "start_frame" || mode == "start_end" || mode == "frame") {
		return nil, invalid("conflicting_reference_formats", "reference_mode cannot be combined with structured references/content")
	}

	if omniType == "edit" {
		if !durationSet || duration != -1 {
			return nil, invalid("invalid_duration", "video editing requires seconds=-1")
		}
	} else if durationSet && duration == -1 {
		return nil, invalid("invalid_duration", "seconds=-1 is only valid with omni_reference_task_type=edit")
	}
	if durationSet && duration != -1 && (duration <= 0 || duration > relaycommon.MaxTaskDurationSeconds) {
		return nil, invalid("invalid_duration", fmt.Sprintf("seconds must be between 1 and %d", relaycommon.MaxTaskDurationSeconds))
	}

	sizeRatio, sizeResolution, sizeErr := normalizeSize(request.Size)
	if sizeErr != nil {
		return nil, invalid("invalid_size", sizeErr.Error())
	}
	aspectRatio := strings.TrimSpace(request.AspectRatio)
	ratioAlias := strings.TrimSpace(request.Ratio)
	if aspectRatio != "" && ratioAlias != "" && !strings.EqualFold(aspectRatio, ratioAlias) {
		return nil, invalid("invalid_aspect_ratio", "aspect_ratio and ratio conflict")
	}
	if aspectRatio == "" {
		aspectRatio = ratioAlias
	}
	if sizeRatio != "" {
		if aspectRatio != "" && !strings.EqualFold(aspectRatio, sizeRatio) {
			return nil, invalid("invalid_aspect_ratio", "size and aspect_ratio conflict")
		}
		if aspectRatio == "" {
			aspectRatio = sizeRatio
		}
	}
	if omniType == "edit" || omniType == "extend" {
		switch {
		case aspectRatio == "":
			aspectRatio = "adaptive"
		case strings.EqualFold(aspectRatio, "adaptive"):
			aspectRatio = "adaptive"
		default:
			return nil, invalid("invalid_aspect_ratio", "video editing and extension require aspect_ratio=adaptive")
		}
	}
	if omniType == "extend" && (!durationSet || duration <= 0) {
		return nil, invalid("invalid_duration", "video extension requires an explicit positive duration")
	}

	hasDraftTask := rawContent && contentHasDraftTask(request.Content)
	if hasDraftTask {
		if durationSet {
			return nil, invalid("invalid_duration", "draft_task inherits the sample duration; omit seconds/duration")
		}
		if !fixedPerCallConfigured(firstNonEmpty(info.OriginModelName, modelName)) {
			return nil, invalid("invalid_duration", "draft_task requests require a fixed per-call price with skip_seconds enabled")
		}
	}

	var references json.RawMessage
	if rawReferences {
		references = request.References
	} else {
		for _, value := range append(append(append([]string{}, images...), videos...), audios...) {
			if err := validateReferenceSource(value); err != nil {
				return nil, invalid("invalid_reference_url", err.Error())
			}
		}
		references, err = buildReferences(mode, images, videos, audios)
		if err != nil {
			return nil, invalid("invalid_reference_count", err.Error())
		}
	}
	hasMedia := rawContent || len(references) > 0 || hasStandardMedia
	if omniType == "edit" || omniType == "extend" {
		if !containsVideo(references, request.Content) {
			return nil, invalid("invalid_reference_count", "video editing and extension require a reference video")
		}
	}

	resolution := strings.ToLower(strings.TrimSpace(request.Resolution))
	if sizeResolution != "" {
		if resolution != "" && resolution != sizeResolution {
			return nil, invalid("invalid_resolution", "size and resolution conflict")
		}
		if resolution == "" {
			resolution = sizeResolution
		}
	}
	publicModel := firstNonEmpty(info.OriginModelName, modelName)
	price, priceEnabled, priceErr := taskcommon.ResolutionPrice(publicModel, resolution)
	if priceErr != nil {
		return nil, invalid("resolution_price_invalid", priceErr.Error())
	}
	if duration <= 0 {
		if priceEnabled {
			// The common price helper leaves Quota=0 when resolution pricing is
			// enabled, so a request without a positive duration would be free.
			return nil, invalid("invalid_duration", "requests without an explicit positive duration cannot use resolution pricing")
		}
		switch {
		case hasDraftTask, omniType == "edit":
			if !fixedPerCallConfigured(publicModel) {
				return nil, invalid("invalid_duration", "requests without an explicit positive duration require a fixed per-call price with skip_seconds enabled")
			}
		default:
			// Normal generation and extension must carry a provider duration;
			// fixed per-call pricing must not silently accept a missing one.
			return nil, invalid("invalid_duration", "seconds is required for normal generation")
		}
	}

	c.Set("task_request", relaycommon.TaskSubmitReq{
		Model:      modelName,
		Prompt:     prompt,
		Resolution: resolution,
		Duration:   duration,
	})
	info.Action = constant.TaskActionTextGenerate
	if hasMedia {
		info.Action = constant.TaskActionGenerate
	}
	return &validatedRequest{
		model:           modelName,
		prompt:          prompt,
		duration:        duration,
		resolution:      resolution,
		aspectRatio:     aspectRatio,
		references:      references,
		content:         request.Content,
		omniType:        omniType,
		draft:           request.Draft,
		assetReview:     request.AssetReview,
		generateAudio:   request.GenerateAudio,
		returnLastFrame: request.ReturnLastFrame,
		price:           price,
		priceEnabled:    priceEnabled,
	}, nil
}

func (r *validatedRequest) buildBody(upstreamModel string) ([]byte, error) {
	body := upstreamRequest{
		Model:                 firstNonEmpty(upstreamModel, r.model),
		Prompt:                r.prompt,
		Resolution:            r.resolution,
		AspectRatio:           r.aspectRatio,
		References:            r.references,
		Content:               r.content,
		OmniReferenceTaskType: r.omniType,
		Draft:                 r.draft,
		AssetReview:           r.assetReview,
		GenerateAudio:         r.generateAudio,
		ReturnLastFrame:       r.returnLastFrame,
	}
	if r.duration != 0 {
		duration := r.duration
		body.Seconds = &duration
	}
	return common.Marshal(body)
}

func readDuration(values ...*flexibleInt) (int, bool, error) {
	duration := 0
	set := false
	for _, value := range values {
		if value == nil {
			continue
		}
		if !set {
			duration = int(*value)
			set = true
			continue
		}
		if int(*value) != duration {
			return 0, false, fmt.Errorf("seconds, duration and duration_seconds must agree")
		}
	}
	return duration, set, nil
}

func collectReferences(values ...string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func appendReferences(values []string, items []string) []string {
	for _, item := range items {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			values = append(values, trimmed)
		}
	}
	return values
}

func buildReferences(mode string, images, videos, audios []string) (json.RawMessage, error) {
	for _, value := range append(append(append([]string{}, images...), videos...), audios...) {
		if err := validateReferenceSource(value); err != nil {
			return nil, err
		}
	}
	items := make([]referenceItem, 0, len(images)+len(videos)+len(audios))
	switch mode {
	case "start_frame":
		if len(images) != 1 || len(videos) != 0 || len(audios) != 0 {
			return nil, fmt.Errorf("start_frame requires exactly one image and no video or audio")
		}
		items = append(items, referenceItem{Type: "image", Role: "first_frame", Source: images[0]})
	case "start_end":
		if len(images) != 2 || len(videos) != 0 || len(audios) != 0 {
			return nil, fmt.Errorf("start_end requires exactly two images and no video or audio")
		}
		items = append(items,
			referenceItem{Type: "image", Role: "first_frame", Source: images[0]},
			referenceItem{Type: "image", Role: "last_frame", Source: images[1]},
		)
	case "frame":
		if len(videos) != 0 || len(audios) != 0 {
			return nil, fmt.Errorf("frame mode does not accept video or audio references")
		}
		switch len(images) {
		case 1:
			items = append(items, referenceItem{Type: "image", Role: "first_frame", Source: images[0]})
		case 2:
			items = append(items,
				referenceItem{Type: "image", Role: "first_frame", Source: images[0]},
				referenceItem{Type: "image", Role: "last_frame", Source: images[1]},
			)
		default:
			return nil, fmt.Errorf("frame mode requires one or two images")
		}
	default:
		for _, value := range images {
			items = append(items, referenceItem{Type: "image", Role: "reference_image", Source: value})
		}
		for _, value := range videos {
			items = append(items, referenceItem{Type: "video", Role: "reference_video", Source: value})
		}
		for _, value := range audios {
			items = append(items, referenceItem{Type: "audio", Role: "reference_audio", Source: value})
		}
	}
	if len(items) == 0 {
		return nil, nil
	}
	data, err := common.Marshal(items)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(data), nil
}

// classifyReferences accepts either the standard string-array alias or the
// structured upstream references array. Structured entries are validated but
// preserved byte-for-byte so unknown provider fields survive the proxy.
func classifyReferences(raw json.RawMessage) ([]string, json.RawMessage, error) {
	var items []json.RawMessage
	if err := common.Unmarshal(raw, &items); err != nil {
		return nil, nil, fmt.Errorf("references must be an array")
	}
	if len(items) == 0 {
		return nil, nil, fmt.Errorf("references must not be empty")
	}
	stringsOnly := true
	for _, item := range items {
		if common.GetJsonType(item) != "string" {
			stringsOnly = false
			break
		}
	}
	if stringsOnly {
		values := make([]string, 0, len(items))
		for index, item := range items {
			var value string
			if err := common.Unmarshal(item, &value); err != nil {
				return nil, nil, fmt.Errorf("references[%d] must be a string", index)
			}
			if strings.TrimSpace(value) == "" {
				return nil, nil, fmt.Errorf("references[%d] must not be empty", index)
			}
			values = append(values, strings.TrimSpace(value))
		}
		return values, nil, nil
	}
	for index, item := range items {
		if common.GetJsonType(item) != "object" {
			return nil, nil, fmt.Errorf("references[%d] must be an object", index)
		}
		var reference referenceItem
		if err := common.Unmarshal(item, &reference); err != nil {
			return nil, nil, fmt.Errorf("references[%d] is invalid", index)
		}
		reference.Type = strings.ToLower(strings.TrimSpace(reference.Type))
		switch reference.Type {
		case "image", "video", "audio":
		default:
			return nil, nil, fmt.Errorf("references[%d].type must be image, video or audio", index)
		}
		if strings.TrimSpace(reference.Source) == "" {
			return nil, nil, fmt.Errorf("references[%d].source is required", index)
		}
		if err := validateReferenceSource(reference.Source); err != nil {
			return nil, nil, fmt.Errorf("references[%d]: %w", index, err)
		}
	}
	compacted, err := common.Marshal(items)
	if err != nil {
		return nil, nil, fmt.Errorf("references must be a valid array")
	}
	return nil, compacted, nil
}

func validateContent(raw json.RawMessage) error {
	var items []json.RawMessage
	if err := common.Unmarshal(raw, &items); err != nil || len(items) == 0 {
		return fmt.Errorf("content must be a non-empty array")
	}
	for index, item := range items {
		if common.GetJsonType(item) != "object" {
			return fmt.Errorf("content[%d] must be an object", index)
		}
		var entry struct {
			Type     string `json:"type"`
			Text     string `json:"text"`
			ImageURL *struct {
				URL string `json:"url"`
			} `json:"image_url"`
			VideoURL *struct {
				URL string `json:"url"`
			} `json:"video_url"`
			AudioURL *struct {
				URL string `json:"url"`
			} `json:"audio_url"`
			DraftTask *struct {
				ID string `json:"id"`
			} `json:"draft_task"`
		}
		if err := common.Unmarshal(item, &entry); err != nil {
			return fmt.Errorf("content[%d] is invalid", index)
		}
		switch strings.ToLower(strings.TrimSpace(entry.Type)) {
		case "text":
			if strings.TrimSpace(entry.Text) == "" {
				return fmt.Errorf("content[%d].text is required", index)
			}
		case "image_url":
			if entry.ImageURL == nil || strings.TrimSpace(entry.ImageURL.URL) == "" {
				return fmt.Errorf("content[%d].image_url.url is required", index)
			}
			if err := validateReferenceSource(entry.ImageURL.URL); err != nil {
				return fmt.Errorf("content[%d]: %w", index, err)
			}
		case "video_url":
			if entry.VideoURL == nil || strings.TrimSpace(entry.VideoURL.URL) == "" {
				return fmt.Errorf("content[%d].video_url.url is required", index)
			}
			if err := validateReferenceSource(entry.VideoURL.URL); err != nil {
				return fmt.Errorf("content[%d]: %w", index, err)
			}
		case "audio_url":
			if entry.AudioURL == nil || strings.TrimSpace(entry.AudioURL.URL) == "" {
				return fmt.Errorf("content[%d].audio_url.url is required", index)
			}
			if err := validateReferenceSource(entry.AudioURL.URL); err != nil {
				return fmt.Errorf("content[%d]: %w", index, err)
			}
		case "draft_task":
			if entry.DraftTask == nil || strings.TrimSpace(entry.DraftTask.ID) == "" {
				return fmt.Errorf("content[%d].draft_task.id is required", index)
			}
		default:
			return fmt.Errorf("content[%d].type is not supported", index)
		}
	}
	return nil
}

func containsVideo(references, content json.RawMessage) bool {
	var items []struct {
		Type     string          `json:"type"`
		Role     string          `json:"role"`
		VideoURL json.RawMessage `json:"video_url"`
	}
	raw := references
	if len(bytes.TrimSpace(raw)) == 0 {
		raw = content
	}
	if len(bytes.TrimSpace(raw)) == 0 || common.Unmarshal(raw, &items) != nil {
		return false
	}
	for _, item := range items {
		if strings.EqualFold(strings.TrimSpace(item.Type), "video") ||
			strings.EqualFold(strings.TrimSpace(item.Type), "video_url") ||
			strings.EqualFold(strings.TrimSpace(item.Role), "reference_video") {
			return true
		}
	}
	return false
}

func contentHasDraftTask(raw json.RawMessage) bool {
	var items []struct {
		Type string `json:"type"`
	}
	if len(bytes.TrimSpace(raw)) == 0 || common.Unmarshal(raw, &items) != nil {
		return false
	}
	for _, item := range items {
		if strings.EqualFold(strings.TrimSpace(item.Type), "draft_task") {
			return true
		}
	}
	return false
}

func present(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null"))
}

func validateReferenceSource(value string) error {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(strings.ToLower(value), "asset://") {
		if len(strings.TrimSpace(value[len("asset://"):])) == 0 {
			return fmt.Errorf("asset reference is missing an ID")
		}
		return nil
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
		return fmt.Errorf("reference media must be a public HTTPS URL or asset:// reference")
	}
	host := strings.TrimRight(strings.ToLower(parsed.Hostname()), ".")
	if host == "" {
		return fmt.Errorf("reference media must include a host")
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return fmt.Errorf("reference media must not point to a local host")
	}
	if isNumericHost(host) {
		return fmt.Errorf("reference media must not use a numeric host")
	}
	if ip := net.ParseIP(host); ip != nil {
		if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() {
			return fmt.Errorf("reference media must not point to a private address")
		}
	}
	return nil
}

func isNumericHost(host string) bool {
	if host == "" {
		return false
	}
	if strings.HasPrefix(host, "0x") {
		return true
	}
	for _, char := range host {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

func normalizeSize(value string) (string, string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return "", "", nil
	}
	switch value {
	case "480p", "720p", "1080p", "4k":
		return "", value, nil
	case "720x1280", "1080x1920", "1024x1792":
		return "9:16", "", nil
	case "1280x720", "1920x1080", "1792x1024":
		return "16:9", "", nil
	case "1024x1024":
		return "1:1", "", nil
	case "1024x768":
		return "4:3", "", nil
	case "768x1024":
		return "3:4", "", nil
	}
	widthText, heightText, ok := strings.Cut(value, "x")
	if !ok {
		return "", "", fmt.Errorf("size must be a pixel size like 1280x720 or a resolution like 720p")
	}
	width, widthErr := strconv.Atoi(strings.TrimSpace(widthText))
	height, heightErr := strconv.Atoi(strings.TrimSpace(heightText))
	if widthErr != nil || heightErr != nil || width <= 0 || height <= 0 {
		return "", "", fmt.Errorf("size must be a positive pixel size")
	}
	a, b := width, height
	for b != 0 {
		a, b = b, a%b
	}
	ratio := fmt.Sprintf("%d:%d", width/a, height/a)
	if ratio == "7:3" {
		ratio = "21:9"
	}
	return ratio, "", nil
}

func fixedPerCallConfigured(modelName string) bool {
	if !billing_setting.GetSkipSeconds(modelName) {
		return false
	}
	if price, ok := ratio_setting.GetModelPrice(modelName, false); ok {
		return price > 0
	}
	price, ok := ratio_setting.GetDefaultModelPriceMap()[modelName]
	return ok && price > 0
}

func invalid(code, message string) *dto.TaskError {
	return service.TaskErrorWrapperLocal(fmt.Errorf("%s", message), code, http.StatusBadRequest)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
