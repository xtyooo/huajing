package seedance

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/channel"
	"github.com/QuantumNous/new-api/relay/channel/task/taskcommon"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relaydto "github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

type submitResponse struct {
	ID     string `json:"id"`
	TaskID string `json:"task_id"`
	Status string `json:"status"`
	Error  any    `json:"error"`
}

type taskResponse struct {
	ID       string `json:"id"`
	TaskID   string `json:"task_id"`
	Status   string `json:"status"`
	Progress any    `json:"progress"`
	Metadata struct {
		URL string `json:"url"`
	} `json:"metadata"`
	Usage struct {
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"` // parsed for diagnostics only; never forwarded as a billing input
	Error   any    `json:"error"`
	Message string `json:"message"`
}

type TaskAdaptor struct {
	taskcommon.BaseBilling
	apiKey  string
	baseURL string
	request *validatedRequest
}

func (a *TaskAdaptor) Init(info *relaycommon.RelayInfo) {
	a.apiKey = info.ApiKey
	a.baseURL = strings.TrimRight(strings.TrimSpace(info.ChannelBaseUrl), "/")
}

func (a *TaskAdaptor) ValidateRequestAndSetAction(c *gin.Context, info *relaycommon.RelayInfo) *dto.TaskError {
	a.request = nil
	request, taskErr := readRequest(c, info)
	if taskErr != nil {
		return taskErr
	}
	a.request = request
	return nil
}

func (a *TaskAdaptor) EstimateBilling(c *gin.Context, info *relaycommon.RelayInfo) map[string]float64 {
	if a.request == nil {
		return nil
	}
	if a.request.priceEnabled && a.request.duration > 0 {
		taskcommon.ApplyResolutionPerSecondBilling(c, info, a.request.resolution, a.request.duration, a.request.price)
		return nil
	}
	if a.request.duration > 0 {
		return map[string]float64{"seconds": float64(a.request.duration)}
	}
	// Fixed per-call pricing: skip_seconds removes the duration ratio.
	return nil
}

func (a *TaskAdaptor) BuildRequestURL(_ *relaycommon.RelayInfo) (string, error) {
	if a.baseURL == "" {
		return "", fmt.Errorf("channel base URL is required")
	}
	return providerVideosURL(a.baseURL), nil
}

func (a *TaskAdaptor) BuildRequestHeader(c *gin.Context, req *http.Request, info *relaycommon.RelayInfo) error {
	req.Header.Set("Authorization", "Bearer "+a.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	idempotencyKey := strings.TrimSpace(c.GetHeader("Idempotency-Key"))
	if idempotencyKey == "" {
		idempotencyKey = info.PublicTaskID
	}
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	return nil
}

func (a *TaskAdaptor) BuildRequestBody(_ *gin.Context, info *relaycommon.RelayInfo) (io.Reader, error) {
	if a.request == nil {
		return nil, fmt.Errorf("validated request is unavailable")
	}
	data, err := a.request.buildBody(info.UpstreamModelName)
	if err != nil {
		return nil, err
	}
	return bytes.NewReader(data), nil
}

func (a *TaskAdaptor) DoRequest(c *gin.Context, info *relaycommon.RelayInfo, body io.Reader) (*http.Response, error) {
	resp, err := channel.DoTaskApiRequest(a, c, info, body)
	if err == nil && resp != nil && (resp.StatusCode == http.StatusCreated || resp.StatusCode == http.StatusAccepted) {
		resp.StatusCode = http.StatusOK
	}
	return resp, err
}

func (a *TaskAdaptor) DoResponse(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (string, []byte, *dto.TaskError) {
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxTaskBytes))
	if err != nil {
		return "", nil, service.TaskErrorWrapper(err, "read_response_body_failed", http.StatusBadGateway)
	}
	var submit submitResponse
	if err := common.Unmarshal(data, &submit); err != nil {
		return "", nil, service.TaskErrorWrapper(fmt.Errorf("decode seedance submit response: %w", err), "unmarshal_response_body_failed", http.StatusBadGateway)
	}
	upstreamID := firstNonEmpty(submit.TaskID, submit.ID)
	if upstreamID == "" || strings.EqualFold(strings.TrimSpace(submit.Status), "failed") {
		message := firstNonEmpty(upstreamErrorMessage(submit.Error), "upstream task failed")
		return "", nil, service.TaskErrorWrapper(fmt.Errorf("upstream submit failed: %s", message), "submit_failed", http.StatusBadGateway)
	}
	video := relaydto.NewOpenAIVideo()
	video.ID = info.PublicTaskID
	video.TaskID = info.PublicTaskID
	video.Model = info.OriginModelName
	video.Status = relaydto.VideoStatusQueued
	video.CreatedAt = time.Now().Unix()
	if a.request != nil && a.request.duration > 0 {
		video.Seconds = strconv.Itoa(a.request.duration)
	}
	c.JSON(http.StatusOK, video)
	return upstreamID, data, nil
}

func (a *TaskAdaptor) FetchTask(baseURL, key string, body map[string]any, proxy string) (*http.Response, error) {
	taskID, ok := body["task_id"].(string)
	if !ok || strings.TrimSpace(taskID) == "" {
		return nil, fmt.Errorf("invalid task_id")
	}
	endpoint := providerVideosURL(baseURL) + "/" + url.PathEscape(strings.TrimSpace(taskID))
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Accept", "application/json")
	client, err := service.GetHttpClientWithProxy(proxy)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("upstream task query returned status %d", resp.StatusCode)
	}
	return resp, nil
}

func (a *TaskAdaptor) ParseTaskResult(data []byte) (*relaycommon.TaskInfo, error) {
	var task taskResponse
	if err := common.Unmarshal(data, &task); err != nil {
		return nil, fmt.Errorf("decode seedance task: %w", err)
	}
	result := &relaycommon.TaskInfo{Status: model.TaskStatusInProgress, Progress: taskcommon.ProgressInProgress}
	switch strings.ToLower(strings.TrimSpace(task.Status)) {
	case "queued", "pending", "submitted", "waiting":
		result.Status = model.TaskStatusQueued
		result.Progress = taskcommon.ProgressQueued
	case "in_progress", "in-progress", "processing", "running", "submitting", "unknown":
		// keep in progress; an unrecognized-but-nonterminal value must not
		// become a permanent failure or an early success
	case "completed", "complete", "success", "succeeded":
		result.Status = model.TaskStatusSuccess
		result.Progress = taskcommon.ProgressComplete
		if validResultURL(task.Metadata.URL) {
			result.Url = strings.TrimSpace(task.Metadata.URL)
		}
		// Empty or invalid URL falls back to the authenticated content endpoint.
		return result, nil
	case "failed", "failure", "error", "cancelled", "canceled", "expired":
		result.Status = model.TaskStatusFailure
		result.Progress = taskcommon.ProgressComplete
		result.Reason = firstNonEmpty(upstreamErrorMessage(task.Error), sanitizeReason(task.Message), "task failed")
		return result, nil
	default:
		return nil, fmt.Errorf("unrecognized seedance task status: %s", common.MaskSensitiveInfo(task.Status))
	}
	if progress, ok := parseProgress(task.Progress); ok {
		result.Progress = progress
	}
	return result, nil
}

func (a *TaskAdaptor) ConvertToOpenAIVideo(task *model.Task) ([]byte, error) {
	video := task.ToOpenAIVideo()
	video.TaskID = task.TaskID
	if task.Status == model.TaskStatusFailure {
		video.Error = &relaydto.OpenAIVideoError{Code: "upstream_error", Message: firstNonEmpty(task.FailReason, "task failed")}
	}
	return common.Marshal(video)
}

func (*TaskAdaptor) GetModelList() []string { return ModelList }
func (*TaskAdaptor) GetChannelName() string { return ChannelName }

func providerVideosURL(base string) string {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if strings.HasSuffix(strings.ToLower(base), "/v1") {
		return base + "/videos"
	}
	return base + "/v1/videos"
}

func validResultURL(value string) bool {
	parsed, err := url.Parse(strings.TrimSpace(value))
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
		return false
	}
	host := strings.TrimRight(strings.ToLower(parsed.Hostname()), ".")
	if host == "" || isNumericHost(host) {
		return false
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return false
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback()
	}
	return true
}

func parseProgress(value any) (string, bool) {
	progress := 0.0
	switch typed := value.(type) {
	case float64:
		progress = typed
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(typed), "%"), 64)
		if err != nil {
			return "", false
		}
		progress = parsed
	default:
		return "", false
	}
	if progress <= 0 {
		return "", false
	}
	if progress > 99 {
		progress = 99
	}
	return fmt.Sprintf("%d%%", int(progress)), true
}

func upstreamErrorMessage(value any) string {
	message := ""
	switch typed := value.(type) {
	case string:
		message = typed
	case map[string]any:
		for _, key := range []string{"message", "detail", "error", "msg", "code"} {
			if text, ok := typed[key].(string); ok && strings.TrimSpace(text) != "" {
				message = text
				break
			}
		}
	}
	return sanitizeReason(message)
}

func sanitizeReason(text string) string {
	text = strings.TrimSpace(common.MaskSensitiveInfo(text))
	runes := []rune(text)
	if len(runes) > 500 {
		runes = runes[:500]
	}
	return string(runes)
}
