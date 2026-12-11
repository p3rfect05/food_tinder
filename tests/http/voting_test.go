package http_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"food_tinder/gen/serverhttp"
	"food_tinder/internal/dto"
	"food_tinder/tests/infra"
)

func TestTwoUsersVoteOnOverlappingProductsAndAggregateScores(t *testing.T) {
	t.Parallel()

	env := infra.NewTestEnv(t)

	products := []dto.Product{
		{ID: uuid.New(), Name: "Cheese and salami sandwich", Description: "Multigrain bread with salami and Gouda"},
		{ID: uuid.New(), Name: "Caesar salad", Description: "Romaine lettuce with chicken and parmesan"},
		{ID: uuid.New(), Name: "Avocado wrap", Description: "Tortilla with avocado and fresh vegetables"},
		{ID: uuid.New(), Name: "Tomato soup", Description: "Creamy tomato soup with basil"},
	}
	require.NoError(t, env.Storage.UpsertProducts(t.Context(), products))

	productA, productB, productC, productD := products[0], products[1], products[2], products[3]

	session1 := createSession(t, env)
	session2 := createSession(t, env)
	assert.NotEqual(t, session1.SessionId, session2.SessionId)

	// User 1 votes on A, B (shared) and C (exclusive, including flip and repeat).
	upsertVote(t, env, session1.SessionId, productA.ID, true)
	upsertVote(t, env, session1.SessionId, productB.ID, true)
	upsertVote(t, env, session1.SessionId, productC.ID, false)
	upsertVote(t, env, session1.SessionId, productC.ID, true)
	upsertVote(t, env, session1.SessionId, productC.ID, true)

	// User 2 votes on A, B (shared) and D (exclusive, flipped from like to dislike).
	upsertVote(t, env, session2.SessionId, productA.ID, true)
	upsertVote(t, env, session2.SessionId, productB.ID, false)
	upsertVote(t, env, session2.SessionId, productD.ID, true)
	upsertVote(t, env, session2.SessionId, productD.ID, false)

	votes1 := listSessionVotes(t, env, session1.SessionId)
	assert.Equal(t, session1.SessionId, votes1.SessionId)
	assert.Equal(t, map[uuid.UUID]bool{
		productA.ID: true,
		productB.ID: true,
		productC.ID: true,
	}, votesToMap(votes1.Votes))

	votes2 := listSessionVotes(t, env, session2.SessionId)
	assert.Equal(t, session2.SessionId, votes2.SessionId)
	assert.Equal(t, map[uuid.UUID]bool{
		productA.ID: true,
		productB.ID: false,
		productD.ID: false,
	}, votesToMap(votes2.Votes))

	scores := listProductScores(t, env, []uuid.UUID{productA.ID, productB.ID, productC.ID, productD.ID})
	require.Len(t, scores.Products, 4)

	scoresByID := make(map[uuid.UUID]serverhttp.ProductScore, len(scores.Products))
	for _, p := range scores.Products {
		scoresByID[p.Id] = p
	}

	assert.Equal(t, serverhttp.ProductScore{
		Id: productA.ID, Name: productA.Name, Description: productA.Description,
		TotalVotes: 2, Likes: 2, AverageScore: 1.0,
	}, scoresByID[productA.ID])

	assert.Equal(t, serverhttp.ProductScore{
		Id: productB.ID, Name: productB.Name, Description: productB.Description,
		TotalVotes: 2, Likes: 1, AverageScore: 0.5,
	}, scoresByID[productB.ID])

	assert.Equal(t, serverhttp.ProductScore{
		Id: productC.ID, Name: productC.Name, Description: productC.Description,
		TotalVotes: 1, Likes: 1, AverageScore: 1.0,
	}, scoresByID[productC.ID])

	assert.Equal(t, serverhttp.ProductScore{
		Id: productD.ID, Name: productD.Name, Description: productD.Description,
		TotalVotes: 1, Likes: 0, AverageScore: 0.0,
	}, scoresByID[productD.ID])
}

func createSession(t *testing.T, env *infra.TestEnv) serverhttp.SessionResponse {
	t.Helper()

	var resp serverhttp.SessionResponse
	doJSON(t, env, http.MethodPost, "/api/v1/sessions", nil, nil, http.StatusCreated, &resp)
	require.NotEqual(t, uuid.Nil, resp.SessionId)

	return resp
}

func upsertVote(t *testing.T, env *infra.TestEnv, sessionID, productID uuid.UUID, isLike bool) {
	t.Helper()

	path := fmt.Sprintf("/api/v1/votes/%s", productID)
	headers := map[string]string{"X-Session-ID": sessionID.String()}
	var resp serverhttp.VoteResponse
	doJSON(t, env, http.MethodPut, path, headers, serverhttp.UpsertVoteRequest{IsLike: isLike}, http.StatusOK, &resp)

	assert.Equal(t, sessionID, resp.SessionId)
	assert.Equal(t, productID, resp.ProductId)
	assert.Equal(t, isLike, resp.IsLike)
}

func listSessionVotes(t *testing.T, env *infra.TestEnv, sessionID uuid.UUID) serverhttp.SessionVotesResponse {
	t.Helper()

	headers := map[string]string{"X-Session-ID": sessionID.String()}
	var resp serverhttp.SessionVotesResponse
	doJSON(t, env, http.MethodGet, "/api/v1/votes", headers, nil, http.StatusOK, &resp)

	return resp
}

func listProductScores(t *testing.T, env *infra.TestEnv, productIDs []uuid.UUID) serverhttp.ProductScoresResponse {
	t.Helper()

	var resp serverhttp.ProductScoresResponse
	doJSON(t, env, http.MethodPost, "/api/v1/products/scores", nil, serverhttp.ProductScoresRequest{ProductIds: productIDs}, http.StatusOK, &resp)

	return resp
}

func doJSON(t *testing.T, env *infra.TestEnv, method, path string, headers map[string]string, reqBody any, wantStatus int, out any) {
	t.Helper()

	var body io.Reader
	if reqBody != nil {
		raw, err := json.Marshal(reqBody)
		require.NoError(t, err)
		body = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(t.Context(), method, env.BaseURL+path, body)
	require.NoError(t, err)
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := env.Client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, wantStatus, resp.StatusCode, "%s %s: %s", method, path, string(respBytes))
	require.NoError(t, json.Unmarshal(respBytes, out))
}

func votesToMap(votes []serverhttp.SessionVoteItem) map[uuid.UUID]bool {
	res := make(map[uuid.UUID]bool, len(votes))
	for _, v := range votes {
		res[v.ProductId] = v.IsLike
	}

	return res
}
