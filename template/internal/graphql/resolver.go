package graph

import "github.com/{{ module_path }}/internal/graphql/generated"

// Resolver is the root dependency container for GraphQL resolvers.
type Resolver struct{}

func (r *Resolver) Query() generated.QueryResolver {
	return &queryResolver{r}
}

func (r *Resolver) Subscription() generated.SubscriptionResolver {
	return &subscriptionResolver{r}
}
