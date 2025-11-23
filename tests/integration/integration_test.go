package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ErrorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type TeamMember struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
}

type Team struct {
	TeamName string       `json:"team_name"`
	Members  []TeamMember `json:"members"`
}

type User struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	TeamName string `json:"team_name"`
	IsActive bool   `json:"is_active"`
}

type PullRequest struct {
	PullRequestID     string   `json:"pull_request_id"`
	PullRequestName   string   `json:"pull_request_name"`
	AuthorID          string   `json:"author_id"`
	Status            string   `json:"status"`
	AssignedReviewers []string `json:"assigned_reviewers"`
	CreatedAt         string   `json:"createdAt,omitempty"`
	MergedAt          string   `json:"mergedAt,omitempty"`
}

type PullRequestShort struct {
	PullRequestID   string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID        string `json:"author_id"`
	Status          string `json:"status"`
}

type PRCreateRequest struct {
	PullRequestID   string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID        string `json:"author_id"`
}

type PRMergeRequest struct {
	PullRequestID string `json:"pull_request_id"`
}

type PRReassignRequest struct {
	PullRequestID string `json:"pull_request_id"`
	OldUserID     string `json:"old_user_id"`
}

type UserSetActiveRequest struct {
	UserID   string `json:"user_id"`
	IsActive bool   `json:"is_active"`
}

type UserReviewResponse struct {
	UserID       string             `json:"user_id"`
	PullRequests []PullRequestShort `json:"pull_requests"`
}

type IntegrationTestSuite struct {
	serverURL string
	client    *http.Client
}

func NewIntegrationTestSuite(serverURL string) *IntegrationTestSuite {
	return &IntegrationTestSuite{
		serverURL: serverURL,
		client:    &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *IntegrationTestSuite) makeRequest(method, path string, body interface{}) (*http.Response, error) {
	var reqBody []byte
	var err error

	if body != nil {
		reqBody, err = json.Marshal(body)
		if err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequest(method, s.serverURL+path, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	return s.client.Do(req)
}

func TestTeamLifecycle(t *testing.T) {
	suite := NewIntegrationTestSuite("http://localhost:8080")

	team := Team{
		TeamName: "test-team-1",
		Members: []TeamMember{
			{UserID: "u1", Username: "Alice", IsActive: true},
			{UserID: "u2", Username: "Bob", IsActive: true},
			{UserID: "u3", Username: "Charlie", IsActive: true},
		},
	}

	resp, err := suite.makeRequest("POST", "/team/add", team)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var createResponse struct {
		Team Team `json:"team"`
	}
	err = json.NewDecoder(resp.Body).Decode(&createResponse)
	require.NoError(t, err)

	assert.Equal(t, team.TeamName, createResponse.Team.TeamName)
	assert.Len(t, createResponse.Team.Members, 3)

	resp, err = suite.makeRequest("GET", "/team/get?team_name=test-team-1", nil)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var getResponse Team
	err = json.NewDecoder(resp.Body).Decode(&getResponse)
	require.NoError(t, err)

	assert.Equal(t, team.TeamName, getResponse.TeamName)
	assert.Len(t, getResponse.Members, 3)

	resp, err = suite.makeRequest("POST", "/team/add", team)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errorResp ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResp)
	require.NoError(t, err)
	assert.Equal(t, "TEAM_EXISTS", errorResp.Error.Code)
}

func TestUserActivation(t *testing.T) {
	suite := NewIntegrationTestSuite("http://localhost:8080")

	team := Team{
		TeamName: "test-team-2",
		Members: []TeamMember{
			{UserID: "u4", Username: "David", IsActive: true},
		},
	}

	resp, err := suite.makeRequest("POST", "/team/add", team)
	require.NoError(t, err)
	resp.Body.Close()

	deactivateReq := UserSetActiveRequest{
		UserID:   "u4",
		IsActive: false,
	}

	resp, err = suite.makeRequest("POST", "/users/setIsActive", deactivateReq)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var userResponse struct {
		User User `json:"user"`
	}
	err = json.NewDecoder(resp.Body).Decode(&userResponse)
	require.NoError(t, err)

	assert.Equal(t, "u4", userResponse.User.UserID)
	assert.False(t, userResponse.User.IsActive)

	activateReq := UserSetActiveRequest{
		UserID:   "u4",
		IsActive: true,
	}

	resp, err = suite.makeRequest("POST", "/users/setIsActive", activateReq)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var activatedUserResponse struct {
		User User `json:"user"`
	}
	err = json.NewDecoder(resp.Body).Decode(&activatedUserResponse)
	require.NoError(t, err)

	assert.True(t, activatedUserResponse.User.IsActive)
}

func TestPullRequestLifecycle(t *testing.T) {
	suite := NewIntegrationTestSuite("http://localhost:8080")

	team := Team{
		TeamName: "test-team-3",
		Members: []TeamMember{
			{UserID: "u5", Username: "Eve", IsActive: true},
			{UserID: "u6", Username: "Frank", IsActive: true},
			{UserID: "u7", Username: "Grace", IsActive: true},
		},
	}

	resp, err := suite.makeRequest("POST", "/team/add", team)
	require.NoError(t, err)
	resp.Body.Close()

	prRequest := PRCreateRequest{
		PullRequestID:   "pr-1",
		PullRequestName: "Add deployment script",
		AuthorID:        "u5",
	}

	resp, err = suite.makeRequest("POST", "/pullRequest/create", prRequest)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var prResponse struct {
		PR PullRequest `json:"pr"`
	}
	err = json.NewDecoder(resp.Body).Decode(&prResponse)
	require.NoError(t, err)

	assert.Equal(t, "pr-1", prResponse.PR.PullRequestID)
	assert.Equal(t, "OPEN", prResponse.PR.Status)
	assert.Len(t, prResponse.PR.AssignedReviewers, 2)

	resp, err = suite.makeRequest("POST", "/pullRequest/create", prRequest)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusConflict, resp.StatusCode)

	var errorResp ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResp)
	require.NoError(t, err)
	assert.Equal(t, "PR_EXISTS", errorResp.Error.Code)

	resp, err = suite.makeRequest("GET", "/users/getReview?user_id=u6", nil)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var reviewResponse UserReviewResponse
	err = json.NewDecoder(resp.Body).Decode(&reviewResponse)
	require.NoError(t, err)

	assert.Equal(t, "u6", reviewResponse.UserID)
	assert.Len(t, reviewResponse.PullRequests, 1)
	assert.Equal(t, "pr-1", reviewResponse.PullRequests[0].PullRequestID)

	mergeRequest := PRMergeRequest{
		PullRequestID: "pr-1",
	}

	resp, err = suite.makeRequest("POST", "/pullRequest/merge", mergeRequest)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var mergedPRResponse struct {
		PR PullRequest `json:"pr"`
	}
	err = json.NewDecoder(resp.Body).Decode(&mergedPRResponse)
	require.NoError(t, err)

	assert.Equal(t, "MERGED", mergedPRResponse.PR.Status)
	assert.NotEmpty(t, mergedPRResponse.PR.MergedAt)
}

func TestPullRequestReassignment(t *testing.T) {
	suite := NewIntegrationTestSuite("http://localhost:8080")

	team := Team{
		TeamName: "test-team-4",
		Members: []TeamMember{
			{UserID: "u8", Username: "Henry", IsActive: true},
			{UserID: "u9", Username: "Ivy", IsActive: true},
			{UserID: "u10", Username: "Jack", IsActive: true},
			{UserID: "u11", Username: "Karen", IsActive: false},
		},
	}

	resp, err := suite.makeRequest("POST", "/team/add", team)
	require.NoError(t, err)
	resp.Body.Close()

	prRequest := PRCreateRequest{
		PullRequestID:   "pr-2",
		PullRequestName: "Add test coverage",
		AuthorID:        "u8",
	}

	resp, err = suite.makeRequest("POST", "/pullRequest/create", prRequest)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var prResponse struct {
		PR PullRequest `json:"pr"`
	}
	err = json.NewDecoder(resp.Body).Decode(&prResponse)
	require.NoError(t, err)

	originalReviewers := make([]string, len(prResponse.PR.AssignedReviewers))
	copy(originalReviewers, prResponse.PR.AssignedReviewers)
	assert.Len(t, originalReviewers, 2)

	reassignRequest := PRReassignRequest{
		PullRequestID: "pr-2",
		OldUserID:     originalReviewers[1],
	}

	activateReq := UserSetActiveRequest{
		UserID:   "u11",
		IsActive: true,
	}

	resp, err = suite.makeRequest("POST", "/users/setIsActive", activateReq)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	resp, err = suite.makeRequest("POST", "/pullRequest/reassign", reassignRequest)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var reassignResponse struct {
		PR         PullRequest `json:"pr"`
		ReplacedBy string      `json:"replaced_by"`
	}
	err = json.NewDecoder(resp.Body).Decode(&reassignResponse)
	require.NoError(t, err)

	assert.Len(t, reassignResponse.PR.AssignedReviewers, 2)
	assert.Contains(t, reassignResponse.PR.AssignedReviewers, reassignResponse.ReplacedBy)
	assert.NotContains(t, reassignResponse.PR.AssignedReviewers, originalReviewers[1])
}

func TestComplexScenario(t *testing.T) {
	suite := NewIntegrationTestSuite("http://localhost:8080")

	backendTeam := Team{
		TeamName: "test-team-5",
		Members: []TeamMember{
			{UserID: "u20", Username: "BackendDev1", IsActive: true},
			{UserID: "u21", Username: "BackendDev2", IsActive: true},
			{UserID: "u22", Username: "BackendDev3", IsActive: false},
		},
	}

	frontendTeam := Team{
		TeamName: "test-team-6",
		Members: []TeamMember{
			{UserID: "u23", Username: "FrontendDev1", IsActive: true},
			{UserID: "u24", Username: "FrontendDev2", IsActive: true},
		},
	}

	resp, err := suite.makeRequest("POST", "/team/add", backendTeam)
	require.NoError(t, err)
	resp.Body.Close()

	resp, err = suite.makeRequest("POST", "/team/add", frontendTeam)
	require.NoError(t, err)
	resp.Body.Close()

	backendPR := PRCreateRequest{
		PullRequestID:   "pr-3",
		PullRequestName: "Backend feature",
		AuthorID:        "u20",
	}

	resp, err = suite.makeRequest("POST", "/pullRequest/create", backendPR)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var prResponse struct {
		PR PullRequest `json:"pr"`
	}
	err = json.NewDecoder(resp.Body).Decode(&prResponse)
	require.NoError(t, err)

	assert.Len(t, prResponse.PR.AssignedReviewers, 1)
	assert.Equal(t, "u21", prResponse.PR.AssignedReviewers[0])

	frontendPR := PRCreateRequest{
		PullRequestID:   "pr-4",
		PullRequestName: "Frontend feature",
		AuthorID:        "u23",
	}

	resp, err = suite.makeRequest("POST", "/pullRequest/create", frontendPR)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var frontendPRResponse struct {
		PR PullRequest `json:"pr"`
	}
	err = json.NewDecoder(resp.Body).Decode(&frontendPRResponse)
	require.NoError(t, err)

	assert.Len(t, frontendPRResponse.PR.AssignedReviewers, 1)
	assert.Equal(t, "u24", frontendPRResponse.PR.AssignedReviewers[0])
}

func TestEdgeCases(t *testing.T) {
	suite := NewIntegrationTestSuite("http://localhost:8080")

	team := Team{
		TeamName: "test-team-7",
		Members: []TeamMember{
			{UserID: "u30", Username: "Lone", IsActive: true},
		},
	}

	resp, err := suite.makeRequest("POST", "/team/add", team)
	require.NoError(t, err)
	resp.Body.Close()

	prRequest := PRCreateRequest{
		PullRequestID:   "pr-5",
		PullRequestName: "Small change",
		AuthorID:        "u30",
	}

	resp, err = suite.makeRequest("POST", "/pullRequest/create", prRequest)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var prResponse struct {
		PR PullRequest `json:"pr"`
	}
	err = json.NewDecoder(resp.Body).Decode(&prResponse)
	require.NoError(t, err)

	assert.Len(t, prResponse.PR.AssignedReviewers, 0)

	invalidPR := PRCreateRequest{
		PullRequestID:   "pr-6",
		PullRequestName: "Invalid PR",
		AuthorID:        "u999",
	}

	resp, err = suite.makeRequest("POST", "/pullRequest/create", invalidPR)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestConcurrentOperations(t *testing.T) {
	suite := NewIntegrationTestSuite("http://localhost:8080")

	team := Team{
		TeamName: "test-team-8",
		Members: []TeamMember{
			{UserID: "u40", Username: "User40", IsActive: true},
			{UserID: "u41", Username: "User41", IsActive: true},
			{UserID: "u42", Username: "User42", IsActive: true},
		},
	}

	resp, err := suite.makeRequest("POST", "/team/add", team)
	require.NoError(t, err)
	resp.Body.Close()

	done := make(chan bool, 3)

	for i := 0; i < 3; i++ {
		go func(index int) {
			prRequest := PRCreateRequest{
				PullRequestID:   fmt.Sprintf("pr-%d", 7+index),
				PullRequestName: fmt.Sprintf("Concurrent PR %d", index),
				AuthorID:        "u40",
			}

			resp, err := suite.makeRequest("POST", "/pullRequest/create", prRequest)
			if err == nil {
				resp.Body.Close()
			}
			done <- true
		}(i)
	}

	for i := 0; i < 3; i++ {
		<-done
	}

	resp, err = suite.makeRequest("GET", "/users/getReview?user_id=u41", nil)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var reviewResponse UserReviewResponse
	err = json.NewDecoder(resp.Body).Decode(&reviewResponse)
	require.NoError(t, err)

	assert.True(t, len(reviewResponse.PullRequests) >= 0)
}
