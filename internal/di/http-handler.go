package di

import (
	"food_tinder/internal/transport/httptransport"
	list_product_scores "food_tinder/internal/transport/httptransport/products/list-product-scores"
	create_session "food_tinder/internal/transport/httptransport/sessions/create-session"
	list_session_votes "food_tinder/internal/transport/httptransport/votes/list-session-votes"
	upsert_vote "food_tinder/internal/transport/httptransport/votes/upsert-vote"
)

func (d *DI) GetHTTPHandlers() *httptransport.Handlers {
	return httptransport.New(
		d.CreateSessionHandler(),
		d.UpsertVoteHandler(),
		d.ListSessionVotesHandler(),
		d.ListProductScoresHandler(),
	)
}

func (d *DI) CreateSessionHandler() *create_session.Handler {
	return create_session.New(d.GetSessionService(), d.Config().Debug)
}

func (d *DI) UpsertVoteHandler() *upsert_vote.Handler {
	return upsert_vote.New(d.GetVoteService(), d.Config().Debug)
}

func (d *DI) ListSessionVotesHandler() *list_session_votes.Handler {
	return list_session_votes.New(d.GetVoteService(), d.Config().Debug)
}

func (d *DI) ListProductScoresHandler() *list_product_scores.Handler {
	return list_product_scores.New(d.GetProductService(), d.Config().Debug, d.Config().MaxProductScoresLimit)
}
