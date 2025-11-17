package handler

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"thugcorp.io/bria_hackathon/logger"
	"thugcorp.io/bria_hackathon/models"
	"thugcorp.io/bria_hackathon/service"
)

type ImageHandler struct {
	service *service.BriaService
	logger  *logger.Logger
}

func NewImageHandler(s *service.BriaService, logger *logger.Logger) *ImageHandler {
	return &ImageHandler{
		service: s,
		logger:  logger,
	}
}

func (h *ImageHandler) GenerateImage(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		h.logger.Error("GenerateImage: Method not allowed", nil)
		return
	}

	// HTMX sends form data, not JSON. Parse form instead.
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		h.logger.Error("GenerateImage: Failed to parse form", err)
		return
	}

	// Build GenerateRequest from form values
	req := models.GenerateRequest{
		Content: struct {
			Purpose        string   `json:"purpose,omitempty"`
			TargetAudience string   `json:"target_audience,omitempty"`
			BrandKeywords  []string `json:"brand_keywords,omitempty"`
		}{
			Purpose:        r.FormValue("purpose"),
			TargetAudience: r.FormValue("target_audience"),
		},
		DesignSystem: struct {
			PrimaryColor   string `json:"primary_color,omitempty"`
			SecondaryColor string `json:"secondary_color,omitempty"`
			Typography     struct {
				FontFamily string `json:"font_family,omitempty"`
			} `json:"typography"`
		}{
			PrimaryColor:   r.FormValue("primary_color"),
			SecondaryColor: r.FormValue("secondary_color"),
		},
		Layout: struct {
			Type       string `json:"type,omitempty"`
			Responsive bool   `json:"responsive,omitempty"`
		}{
			Type:       r.FormValue("layout_type"),
			Responsive: true, // Default to responsive
		},
		VisualStyle: struct {
			Mood           string `json:"mood,omitempty"`
			AnimationStyle string `json:"animation_style,omitempty"`
		}{
			Mood: r.FormValue("mood"),
		},
		Technical: struct {
			Framework   string `json:"framework,omitempty"`
			Performance string `json:"performance,omitempty"`
		}{
			Framework: r.FormValue("framework"),
		},
		Output: struct {
			Format         string   `json:"format,omitempty"`
			IncludeCode    bool     `json:"include_code,omitempty"`
			ExportVariants []string `json:"export_variants,omitempty"`
		}{
			Format:      "png",
			IncludeCode: false,
		},
		Metadata: struct {
			ProjectName string `json:"project_name,omitempty"`
			Timestamp   string `json:"timestamp,omitempty"`
		}{
			ProjectName: "Bria Generated",
			Timestamp:   time.Now().Format(time.RFC3339),
		},
	}

	// Set typography font family
	req.DesignSystem.Typography.FontFamily = r.FormValue("font_family")

	// Parse components from checkboxes
	components := r.Form["components"]
	if len(components) > 0 {
		req.Components = make([]struct {
			Type         string   `json:"type"`
			Count        int      `json:"count,omitempty"`
			States       []string `json:"states,omitempty"`
			Interactions []string `json:"interactions,omitempty"`
		}, len(components))
		
		for i, comp := range components {
			req.Components[i].Type = comp
			req.Components[i].Count = 1
		}
	}

	h.logger.Info(fmt.Sprintf("Generating image with purpose: %s", req.Content.Purpose))	// 1. Generate image (get status URL)
	result, err := h.service.GenerateImage(req)
	if err != nil {
		http.Error(w, "Failed to generate image: "+err.Error(), http.StatusInternalServerError)
		h.logger.Error("GenerateImage: Failed to generate image", err)
		return
	}

	// 2. Wait for completion and get image URL
	completedResult, err := h.service.WaitForImageCompletion(result.StatusURL, 2*time.Minute)
	if err != nil {
		http.Error(w, "Failed to complete image generation: "+err.Error(), http.StatusInternalServerError)
		h.logger.Error("GenerateImage: Failed to complete image generation", err)
		return
	}

	imageURL := completedResult.ImageURL
	if imageURL == "" {
		h.logger.Error("GenerateImage: Image URL is empty", nil)
		http.Error(w, "Image URL not found in response", http.StatusInternalServerError)
		return
	}

	// 3. Download the image data
	imageData, contentType, err := h.service.DownloadImage(imageURL)
	if err != nil {
		h.logger.Error("GenerateImage: Failed to download image", err)
		http.Error(w, "Failed to download image: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 4 Return HTML with embedded image for HTMX
	base64Image := base64.StdEncoding.EncodeToString(imageData)

	html := fmt.Sprintf(`
		<div class="space-y-4 animate-fade-in">
			<div class="bg-green-500/20 border border-green-500/50 rounded-xl p-4 mb-4">
				<div class="flex items-center space-x-2">
					<svg class="w-5 h-5 text-green-400" fill="currentColor" viewBox="0 0 20 20">
						<path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd"></path>
					</svg>
					<span class="text-green-400 font-semibold">Image Generated Successfully!</span>
				</div>
			</div>
			<div class="relative group">
				<img 
					src="data:%s;base64,%s" 
					alt="Generated Image" 
					class="relative w-full h-auto rounded-xl shadow-2xl border border-white/20"
				/>
			</div>
			<div class="flex flex-wrap gap-3">
				<a 
					href="data:%s;base64,%s" 
					download="bria_generated_%d.png"
					class="flex-1 min-w-[200px] bg-gradient-to-r from-purple-600 to-pink-600 hover:from-purple-700 hover:to-pink-700 text-white font-semibold py-3 px-6 rounded-xl transition-all duration-200 transform hover:scale-105 shadow-lg flex items-center justify-center space-x-2"
				>
					<span>Download Image</span>
				</a>
				<button 
					onclick="location.reload()" 
					class="bg-white/10 hover:bg-white/20 text-white font-semibold py-3 px-6 rounded-xl transition-all duration-200 border border-white/20 flex items-center justify-center space-x-2"
				>
					<span>Generate Another</span>
				</button>
			</div>
		</div>
	`, contentType, base64Image, contentType, base64Image, time.Now().Unix())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

func (h *ImageHandler) GetImageStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		h.logger.Error("GetImageStatus: Method not allowed", nil)
		return
	}

	statusURL := r.URL.Query().Get("status_url")
	if statusURL == "" {
		http.Error(w, "status_url query parameter is required", http.StatusBadRequest)
		h.logger.Error("GetImageStatus: status_url query parameter is required", nil)
		return
	}

	result, err := h.service.WaitForImageCompletion(statusURL, 2*time.Minute)
	if err != nil {
		http.Error(w, "Failed to get image status: "+err.Error(), http.StatusInternalServerError)
		h.logger.Error("GetImageStatus: Failed to get image status", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *ImageHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/generate-image", h.GenerateImage)
	mux.HandleFunc("/api/image-status", h.GetImageStatus)
}
