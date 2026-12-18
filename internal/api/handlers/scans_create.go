package handlers

import (
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"

	v1 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/models"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/types"
	"github.com/gin-gonic/gin"
)

func (a *API) CreateScanHandler(c *gin.Context) {
	var req models.CreateScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON body"})
		return
	}

	targetRef := scanTargetRef(req)
	if targetRef == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "scan target is required"})
		return
	}

	workspaceID, _ := c.Get(string(types.WorkspaceIDKey))
	idStr := workspaceID.(string)

	ipCount, apiCount, webappCount := scanBillingCounts(req)

	// 1. Billing Pre-flight Check
	check, err := a.GRPCClient.PreFlightCheck(c.Request.Context(), idStr, ipCount, apiCount, webappCount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Billing system unavailable"})
		return
	}

	if !check.SufficientBalance {
		c.JSON(http.StatusPaymentRequired, gin.H{
			"error":               "Insufficient token balance",
			"estimated_cost":      check.EstimatedCost,
			"current_balance":     check.CurrentBalance,
			"required_additional": check.EstimatedCost - check.CurrentBalance,
		})
		return
	}

	// 2. Launch Scan
	var registry *v1.RegistryAuth
	if req.RegistryHost != "" {
		registry = &v1.RegistryAuth{Host: req.RegistryHost, Username: req.RegistryUsername, Password: req.RegistryPassword}
	}
	resp, err := a.GRPCClient.StartScan(c.Request.Context(), targetRef, registry)
	if err != nil {
		log.Printf("Failed to start scan via gRPC: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start workflow orchestrator"})
		return
	}

	log.Printf("Started Orchestration Workflow for scanID: %s", resp.ScanId)

	res := models.CreateScanResponse{
		ScanID: resp.ScanId,
		Status: resp.Status,
	}

	c.JSON(http.StatusCreated, res)
}

func scanConsumptionReason(req models.CreateScanRequest, targetRef string) string {
	if strings.EqualFold(strings.TrimSpace(req.Scope), "topology") {
		targetIDs := scanTargetIDs(req)
		if len(targetIDs) == 0 {
			return "Scan consumption: topology all"
		}
		return "Scan consumption: topology selection (" + strconv.Itoa(len(targetIDs)) + " targets)"
	}

	return truncateBillingReason("Scan consumption: " + targetRef)
}

func truncateBillingReason(reason string) string {
	const maxBillingReasonLength = 255
	if len(reason) <= maxBillingReasonLength {
		return reason
	}
	return reason[:maxBillingReasonLength]
}

func scanBillingCounts(req models.CreateScanRequest) (int32, int32, int32) {
	ipCount := req.IpCount
	apiCount := req.ApiCount
	webappCount := req.WebappCount

	if strings.EqualFold(strings.TrimSpace(req.Scope), "topology") &&
		ipCount == 0 && apiCount == 0 && webappCount == 0 {
		targetIDs := scanTargetIDs(req)
		if len(targetIDs) > 0 {
			webappCount = int32(len(targetIDs))
		} else {
			webappCount = 1
		}
	}

	return ipCount, apiCount, webappCount
}

func scanTargetIDs(req models.CreateScanRequest) []string {
	targetIDs := make([]string, 0, len(req.TargetNodeIDs))
	seen := map[string]struct{}{}
	for _, targetID := range req.TargetNodeIDs {
		normalized := strings.TrimSpace(targetID)
		if normalized == "" {
			continue
		}
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		targetIDs = append(targetIDs, normalized)
	}
	sort.Strings(targetIDs)
	return targetIDs
}

func scanTargetRef(req models.CreateScanRequest) string {
	if strings.TrimSpace(req.TargetImage) != "" {
		return strings.TrimSpace(req.TargetImage)
	}

	if strings.EqualFold(strings.TrimSpace(req.Scope), "topology") {
		targetIDs := scanTargetIDs(req)
		if len(targetIDs) == 0 {
			return "topology:all"
		}
		return "topology:" + strings.Join(targetIDs, ",")
	}

	return ""
}
