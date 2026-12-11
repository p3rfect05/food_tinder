package httptransport

import (
	"food_tinder/gen/serverhttp"
	list_product_scores "food_tinder/internal/transport/httptransport/products/list-product-scores"
	create_session "food_tinder/internal/transport/httptransport/sessions/create-session"
	list_session_votes "food_tinder/internal/transport/httptransport/votes/list-session-votes"
	upsert_vote "food_tinder/internal/transport/httptransport/votes/upsert-vote"
)

// Compile-time check that *Handlers implements the generated StrictServerInterface
// (uses a typed nil pointer so it allocates nothing at runtime).
var _ serverhttp.StrictServerInterface = (*Handlers)(nil)

// Type aliases give each embedded handler a unique field name inside Handlers,
// since Go forbids embedding multiple structs that share the same unqualified name ("Handler").
// Using "=" keeps the exact underlying type without requiring type conversions.
type (
	CreateSessionHandler     = create_session.Handler
	UpsertVoteHandler        = upsert_vote.Handler
	ListSessionVotesHandler  = list_session_votes.Handler
	ListProductScoresHandler = list_product_scores.Handler
)

type Handlers struct {
	*CreateSessionHandler
	*UpsertVoteHandler
	*ListSessionVotesHandler
	*ListProductScoresHandler
}

func New(
	createSessionHandler *CreateSessionHandler,
	upsertVoteHandler *UpsertVoteHandler,
	listSessionVotesHandler *ListSessionVotesHandler,
	listProductScoresHandler *ListProductScoresHandler,
) *Handlers {
	return &Handlers{
		CreateSessionHandler:     createSessionHandler,
		UpsertVoteHandler:        upsertVoteHandler,
		ListSessionVotesHandler:  listSessionVotesHandler,
		ListProductScoresHandler: listProductScoresHandler,
	}
}
