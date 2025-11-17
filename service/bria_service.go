package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"thugcorp.io/bria_hackathon/logger"
	"thugcorp.io/bria_hackathon/models"
)

type BriaService struct {
	apiToken *string
	baseuRL  *string
	logger   *logger.Logger
}

func NewBriaService(apiToken, baseURL *string, logger *logger.Logger) *BriaService {
	return &BriaService{
		apiToken: apiToken,
		baseuRL:  baseURL,
		logger:   logger,
	}
}

func (s *BriaService) GenerateImage(req models.GenerateRequest) (*models.GenerateResponse, error) {
	// convert to BRIA api payload format
	payload, err := s.convertToBriaRequest(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to convert to BRIA request: %w", err)
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("Failed to marshal payload: %w", err)
	}

	httpReq, err := http.NewRequest("POST", *s.baseuRL, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("Failed to create HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("api_token", *s.apiToken)

	httpRes, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("Failed to send HTTP request: %w", err)
	}
	defer httpRes.Body.Close()

	body, err := io.ReadAll(httpRes.Body)
	if err != nil {
		return nil, fmt.Errorf("Failed to read HTTP response body: %w", err)
	}

	// Accept both 200 OK and 202 Accepted (async processing)
	if httpRes.StatusCode != http.StatusOK && httpRes.StatusCode != http.StatusAccepted {
		return nil, fmt.Errorf("API request failed with status %d: %s", httpRes.StatusCode, string(body))
	}

	var briaRes models.BriaAPIResponse
	if err := json.Unmarshal(body, &briaRes); err != nil {
		return nil, fmt.Errorf("Failed to unmarshal API response: %w", err)
	}

	response := &models.GenerateResponse{
		ID:        fmt.Sprintf("%d", time.Now().UnixNano()),
		StatusURL: briaRes.StatusURL,
		Status:    "pending",
		CreatedAt: time.Now().Format(time.RFC3339),
	}

	return response, nil

}

func (s *BriaService) GetImageStatus(statusURL string) (*models.StatusResponse, error) {
	httpReq, err := http.NewRequest("GET", statusURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Failed to create HTTP request: %w", err)
	}

	httpReq.Header.Set("api_token", *s.apiToken)

	httpRes, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("Failed to send HTTP request: %w", err)
	}
	defer httpRes.Body.Close()

	body, err := io.ReadAll(httpRes.Body)
	if err != nil {
		return nil, fmt.Errorf("Failed to read HTTP response body: %w", err)
	}

	if httpRes.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", httpRes.StatusCode, string(body))
	}

	var statusRes models.StatusResponse
	if err := json.Unmarshal(body, &statusRes); err != nil {
		return nil, fmt.Errorf("Failed to unmarshal API response: %w", err)
	}

	return &statusRes, nil
}

func (s *BriaService) WaitForImageCompletion(statusURL string, pollInterval time.Duration) (*models.GenerateResponse, error) {
	timeout := time.After(pollInterval)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			return nil, fmt.Errorf("Timeout reached while waiting for image generation to complete")
		case <-ticker.C:
			statusRes, err := s.GetImageStatus(statusURL)
			if err != nil {
				return nil, fmt.Errorf("Failed to get image status: %w", err)
			}

			if strings.ToLower(statusRes.Status) == "completed" {
				return &models.GenerateResponse{
					Status:   "completed",
					ImageURL: statusRes.Result.ImageURL,
				}, nil
			} else if strings.ToLower(statusRes.Status) == "failed" {
				return &models.GenerateResponse{
					Status: "Error",
				}, nil
			}
		}
	}
}

func (s *BriaService) DownloadImage(imageURL string) ([]byte, string, error) {
	httpReq, err := http.NewRequest("GET", imageURL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("Failed to create HTTP request: %w", err)
	}

	httpRes, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, "", fmt.Errorf("Failed to send HTTP request: %w", err)
	}
	defer httpRes.Body.Close()

	if httpRes.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(httpRes.Body)
		return nil, "", fmt.Errorf("Image download failed with status %d: %s", httpRes.StatusCode, string(body))
	}

	imageData, err := io.ReadAll(httpRes.Body)
	if err != nil {
		return nil, "", fmt.Errorf("Failed to read image data: %w", err)
	}

	contentType := httpRes.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "image/png" // default to png
	}
	return imageData, contentType, nil
}

func (s *BriaService) convertToBriaRequest(req models.GenerateRequest) (map[string]interface{}, error) {
	// convert structured data to text prompt
	textPrompt := s.buildTextPrompt(req)

	payload := map[string]interface{}{
		"prompt": textPrompt,
		// Add other necessary fields as per BRIA API specification
	}

	return payload, nil
}

func (s *BriaService) buildTextPrompt(req models.GenerateRequest) string {
	var parts []string

	// Add design system details
	if req.DesignSystem.PrimaryColor != "" {
		parts = append(parts, fmt.Sprintf("Primary Color: %s.", req.DesignSystem.PrimaryColor))
	}
	if req.DesignSystem.SecondaryColor != "" {
		parts = append(parts, fmt.Sprintf("Secondary Color: %s.", req.DesignSystem.SecondaryColor))
	}
	if req.DesignSystem.Typography.FontFamily != "" {
		parts = append(parts, fmt.Sprintf("Typography: %s.", req.DesignSystem.Typography.FontFamily))
	}

	// Add layout details
	if req.Layout.Type != "" {
		parts = append(parts, fmt.Sprintf("Layout Type: %s.", req.Layout.Type))
	}
	if req.Layout.Responsive {
		parts = append(parts, "Responsive design.")
	}

	// Add components
	if len(req.Components) > 0 {
		var compParts []string
		for _, comp := range req.Components {
			compDesc := fmt.Sprintf("%d %s(s)", comp.Count, comp.Type)
			if len(comp.States) > 0 {
				compDesc += fmt.Sprintf(" with states: %s", strings.Join(comp.States, ", "))
			}
			if len(comp.Interactions) > 0 {
				compDesc += fmt.Sprintf(" and interactions: %s", strings.Join(comp.Interactions, ", "))
			}
			compParts = append(compParts, compDesc)
		}
		parts = append(parts, "Components: "+strings.Join(compParts, "; ")+".")
	}

	// Add visual style
	if req.VisualStyle.Mood != "" {
		parts = append(parts, fmt.Sprintf("Mood: %s.", req.VisualStyle.Mood))
	}
	if req.VisualStyle.AnimationStyle != "" {
		parts = append(parts, fmt.Sprintf("Animation Style: %s.", req.VisualStyle.AnimationStyle))
	}

	// Add purpose and context
	if req.Content.Purpose != "" {
		parts = append(parts, fmt.Sprintf("Purpose: %s.", req.Content.Purpose))
	} else {
		parts = append(parts, "A Modern web UI design.")
	}
	if req.Content.TargetAudience != "" {
		parts = append(parts, fmt.Sprintf("Target Audience: %s.", req.Content.TargetAudience))
	}
	if len(req.Content.BrandKeywords) > 0 {
		parts = append(parts, fmt.Sprintf("Brand Keywords: %s.", strings.Join(req.Content.BrandKeywords, ", ")))
	}

	// Add technical constraints
	if req.Technical.Framework != "" {
		parts = append(parts, fmt.Sprintf("Framework: %s.", req.Technical.Framework))
	}
	if req.Technical.Performance != "" {
		parts = append(parts, fmt.Sprintf("Performance: %s.", req.Technical.Performance))
	}

	// Add generation parameters
	if req.Generation.Seed != 0 {
		parts = append(parts, fmt.Sprintf("Seed: %d.", req.Generation.Seed))
	}
	if req.Generation.StyleReference != "" {
		parts = append(parts, fmt.Sprintf("Style Reference: %s.", req.Generation.StyleReference))
	}

	// Add output specifications
	if req.Output.Format != "" {
		parts = append(parts, fmt.Sprintf("Output Format: %s.", req.Output.Format))
	}
	if req.Output.IncludeCode {
		parts = append(parts, "Include code alongside the design.")
	}
	if len(req.Output.ExportVariants) > 0 {
		parts = append(parts, "Export Variants: "+strings.Join(req.Output.ExportVariants, ", ")+".")
	}

	// Meta Information
	if req.Metadata.ProjectName != "" {
		parts = append(parts, fmt.Sprintf("Project Name: %s.", req.Metadata.ProjectName))
	}
	if req.Metadata.Timestamp != "" {
		parts = append(parts, fmt.Sprintf("Timestamp: %s.", req.Metadata.Timestamp))
	}

	// Combine all parts into a single prompt
	return strings.Join(parts, " ")
}
