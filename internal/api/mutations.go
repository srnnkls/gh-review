package api

import (
	"errors"
	"fmt"
	"strings"
)

// CreateReviewInput names the pull request and commit a new pending review attaches to.
type CreateReviewInput struct {
	PRNodeID  string
	CommitOID string
}

// CreateReviewResult is the review CreateReview started.
type CreateReviewResult struct {
	ID    string
	State string
}

// CreateReview starts a pending review on the pull request and commit input names.
func (c *Client) CreateReview(input CreateReviewInput) (*CreateReviewResult, error) {
	prNodeID := strings.TrimSpace(input.PRNodeID)
	if prNodeID == "" {
		return nil, errors.New("PR node ID required")
	}

	commitOID := strings.TrimSpace(input.CommitOID)

	const mutation = `mutation CreateReview($input: AddPullRequestReviewInput!) {
  addPullRequestReview(input: $input) {
    pullRequestReview {
      id
      state
    }
  }
}`

	mutationInput := map[string]interface{}{
		"pullRequestId": prNodeID,
	}
	if commitOID != "" {
		mutationInput["commitOID"] = commitOID
	}

	variables := map[string]interface{}{
		"input": mutationInput,
	}

	var response struct {
		AddPullRequestReview struct {
			PullRequestReview struct {
				ID    string `json:"id"`
				State string `json:"state"`
			} `json:"pullRequestReview"`
		} `json:"addPullRequestReview"`
	}

	if err := c.gql.Do(mutation, variables, &response); err != nil {
		return nil, fmt.Errorf("create review: %w", err)
	}

	id := strings.TrimSpace(response.AddPullRequestReview.PullRequestReview.ID)
	if id == "" {
		return nil, errors.New("create review returned empty ID")
	}

	return &CreateReviewResult{
		ID:    id,
		State: response.AddPullRequestReview.PullRequestReview.State,
	}, nil
}

// AddThreadInput is a comment to add to a pending review; StartLine and StartSide span several lines.
type AddThreadInput struct {
	ReviewID  string
	Path      string
	Line      int
	Side      string
	Body      string
	StartLine *int
	StartSide *string
}

// AddThreadResult is the review thread AddThread created.
type AddThreadResult struct {
	ThreadID string
	Path     string
	Line     int
	Outdated bool
}

// AddThread adds a comment thread to the pending review input names.
func (c *Client) AddThread(input AddThreadInput) (*AddThreadResult, error) {
	reviewID := strings.TrimSpace(input.ReviewID)
	if reviewID == "" {
		return nil, errors.New("review ID required")
	}
	if !strings.HasPrefix(reviewID, "PRR_") {
		return nil, fmt.Errorf("invalid review ID %q: expected GraphQL node ID", reviewID)
	}

	path := strings.TrimSpace(input.Path)
	if path == "" {
		return nil, errors.New("path required")
	}
	if input.Line <= 0 {
		return nil, errors.New("line must be positive")
	}

	body := strings.TrimSpace(input.Body)
	if body == "" {
		return nil, errors.New("body required")
	}

	side := strings.ToUpper(strings.TrimSpace(input.Side))
	if side == "" {
		side = "RIGHT"
	}

	const mutation = `mutation AddThread($input: AddPullRequestReviewThreadInput!) {
  addPullRequestReviewThread(input: $input) {
    thread {
      id
      path
      line
      isOutdated
    }
  }
}`

	mutationInput := map[string]interface{}{
		"pullRequestReviewId": reviewID,
		"path":                path,
		"line":                input.Line,
		"side":                side,
		"body":                body,
	}
	if input.StartLine != nil {
		mutationInput["startLine"] = *input.StartLine
	}
	if input.StartSide != nil {
		mutationInput["startSide"] = strings.ToUpper(*input.StartSide)
	}

	variables := map[string]interface{}{
		"input": mutationInput,
	}

	var response struct {
		AddPullRequestReviewThread struct {
			Thread struct {
				ID         string `json:"id"`
				Path       string `json:"path"`
				Line       *int   `json:"line"`
				IsOutdated bool   `json:"isOutdated"`
			} `json:"thread"`
		} `json:"addPullRequestReviewThread"`
	}

	if err := c.gql.Do(mutation, variables, &response); err != nil {
		return nil, fmt.Errorf("add thread: %w", err)
	}

	threadID := strings.TrimSpace(response.AddPullRequestReviewThread.Thread.ID)
	if threadID == "" {
		return nil, errors.New("add thread returned empty ID")
	}

	line := 0
	if response.AddPullRequestReviewThread.Thread.Line != nil {
		line = *response.AddPullRequestReviewThread.Thread.Line
	}

	return &AddThreadResult{
		ThreadID: threadID,
		Path:     response.AddPullRequestReviewThread.Thread.Path,
		Line:     line,
		Outdated: response.AddPullRequestReviewThread.Thread.IsOutdated,
	}, nil
}

// UpdateCommentInput is the new body of a review comment.
type UpdateCommentInput struct {
	CommentID string
	Body      string
}

// UpdateComment replaces the body of the review comment input names.
func (c *Client) UpdateComment(input UpdateCommentInput) error {
	commentID := strings.TrimSpace(input.CommentID)
	if commentID == "" {
		return errors.New("comment ID required")
	}
	if !strings.HasPrefix(commentID, "PRRC_") {
		return fmt.Errorf("invalid comment ID %q: expected GraphQL node ID", commentID)
	}

	body := strings.TrimSpace(input.Body)
	if body == "" {
		return errors.New("body required")
	}

	const mutation = `mutation UpdateComment($input: UpdatePullRequestReviewCommentInput!) {
  updatePullRequestReviewComment(input: $input) {
    pullRequestReviewComment {
      id
    }
  }
}`

	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"pullRequestReviewCommentId": commentID,
			"body":                       body,
		},
	}

	var response struct {
		UpdatePullRequestReviewComment struct {
			PullRequestReviewComment struct {
				ID string `json:"id"`
			} `json:"pullRequestReviewComment"`
		} `json:"updatePullRequestReviewComment"`
	}

	if err := c.gql.Do(mutation, variables, &response); err != nil {
		return fmt.Errorf("update comment: %w", err)
	}

	return nil
}

// DeleteComment deletes the review comment with node ID commentID.
func (c *Client) DeleteComment(commentID string) error {
	commentID = strings.TrimSpace(commentID)
	if commentID == "" {
		return errors.New("comment ID required")
	}
	if !strings.HasPrefix(commentID, "PRRC_") {
		return fmt.Errorf("invalid comment ID %q: expected GraphQL node ID", commentID)
	}

	const mutation = `mutation DeleteComment($input: DeletePullRequestReviewCommentInput!) {
  deletePullRequestReviewComment(input: $input) {
    clientMutationId
  }
}`

	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"id": commentID,
		},
	}

	var response struct {
		DeletePullRequestReviewComment struct {
			ClientMutationID *string `json:"clientMutationId"`
		} `json:"deletePullRequestReviewComment"`
	}

	if err := c.gql.Do(mutation, variables, &response); err != nil {
		return fmt.Errorf("delete comment: %w", err)
	}

	return nil
}

// SubmitReviewInput is a pending review to submit, its verdict event and an optional body.
type SubmitReviewInput struct {
	ReviewID string
	Event    string
	Body     string
}

// SubmitReview submits the pending review input names with its event: APPROVE, REQUEST_CHANGES or COMMENT.
func (c *Client) SubmitReview(input SubmitReviewInput) error {
	reviewID := strings.TrimSpace(input.ReviewID)
	if reviewID == "" {
		return errors.New("review ID required")
	}
	if !strings.HasPrefix(reviewID, "PRR_") {
		return fmt.Errorf("invalid review ID %q: expected GraphQL node ID", reviewID)
	}

	event := strings.ToUpper(strings.TrimSpace(input.Event))
	if event == "" {
		return errors.New("event required")
	}

	const mutation = `mutation SubmitReview($input: SubmitPullRequestReviewInput!) {
  submitPullRequestReview(input: $input) {
    pullRequestReview {
      id
      state
    }
  }
}`

	mutationInput := map[string]interface{}{
		"pullRequestReviewId": reviewID,
		"event":               event,
	}
	if body := strings.TrimSpace(input.Body); body != "" {
		mutationInput["body"] = body
	}

	variables := map[string]interface{}{
		"input": mutationInput,
	}

	var response struct {
		SubmitPullRequestReview struct {
			PullRequestReview struct {
				ID    string `json:"id"`
				State string `json:"state"`
			} `json:"pullRequestReview"`
		} `json:"submitPullRequestReview"`
	}

	if err := c.gql.Do(mutation, variables, &response); err != nil {
		return fmt.Errorf("submit review: %w", err)
	}

	return nil
}

// DeleteReview discards the pending review with node ID reviewID.
func (c *Client) DeleteReview(reviewID string) error {
	reviewID = strings.TrimSpace(reviewID)
	if reviewID == "" {
		return errors.New("review ID required")
	}
	if !strings.HasPrefix(reviewID, "PRR_") {
		return fmt.Errorf("invalid review ID %q: expected GraphQL node ID", reviewID)
	}

	const mutation = `mutation DeleteReview($input: DeletePullRequestReviewInput!) {
  deletePullRequestReview(input: $input) {
    clientMutationId
  }
}`

	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"pullRequestReviewId": reviewID,
		},
	}

	var response struct {
		DeletePullRequestReview struct {
			ClientMutationID *string `json:"clientMutationId"`
		} `json:"deletePullRequestReview"`
	}

	if err := c.gql.Do(mutation, variables, &response); err != nil {
		return fmt.Errorf("delete review: %w", err)
	}

	return nil
}

// ReplyThreadInput is a reply to a review thread.
type ReplyThreadInput struct {
	ThreadID string
	Body     string
}

// ReplyThreadResult is the comment ReplyThread posted.
type ReplyThreadResult struct {
	ID  string
	URL string
}

// ReplyThread posts a reply to the review thread input names.
func (c *Client) ReplyThread(input ReplyThreadInput) (*ReplyThreadResult, error) {
	threadID := strings.TrimSpace(input.ThreadID)
	if threadID == "" {
		return nil, errors.New("thread ID required")
	}
	if !strings.HasPrefix(threadID, "PRRT_") {
		return nil, fmt.Errorf("invalid thread ID %q: expected GraphQL thread node ID", threadID)
	}

	body := strings.TrimSpace(input.Body)
	if body == "" {
		return nil, errors.New("body required")
	}

	const mutation = `mutation ReplyThread($input: AddPullRequestReviewThreadReplyInput!) {
  addPullRequestReviewThreadReply(input: $input) {
    comment {
      id
      url
    }
  }
}`

	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"pullRequestReviewThreadId": threadID,
			"body":                      body,
		},
	}

	var response struct {
		AddPullRequestReviewThreadReply struct {
			Comment struct {
				ID  string `json:"id"`
				URL string `json:"url"`
			} `json:"comment"`
		} `json:"addPullRequestReviewThreadReply"`
	}

	if err := c.gql.Do(mutation, variables, &response); err != nil {
		return nil, fmt.Errorf("reply to thread: %w", err)
	}

	id := strings.TrimSpace(response.AddPullRequestReviewThreadReply.Comment.ID)
	if id == "" {
		return nil, errors.New("reply returned empty comment ID")
	}

	return &ReplyThreadResult{
		ID:  id,
		URL: response.AddPullRequestReviewThreadReply.Comment.URL,
	}, nil
}

// ResolveThreadResult is a review thread's resolution after ResolveThread.
type ResolveThreadResult struct {
	ThreadID   string
	IsResolved bool
}

// ResolveThread marks the review thread with node ID threadID resolved.
func (c *Client) ResolveThread(threadID string) (*ResolveThreadResult, error) {
	threadID = strings.TrimSpace(threadID)
	if threadID == "" {
		return nil, errors.New("thread ID required")
	}
	if !strings.HasPrefix(threadID, "PRRT_") {
		return nil, fmt.Errorf("invalid thread ID %q: expected GraphQL thread node ID", threadID)
	}

	const mutation = `mutation ResolveThread($input: ResolveReviewThreadInput!) {
  resolveReviewThread(input: $input) {
    thread {
      id
      isResolved
    }
  }
}`

	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"threadId": threadID,
		},
	}

	var response struct {
		ResolveReviewThread struct {
			Thread struct {
				ID         string `json:"id"`
				IsResolved bool   `json:"isResolved"`
			} `json:"thread"`
		} `json:"resolveReviewThread"`
	}

	if err := c.gql.Do(mutation, variables, &response); err != nil {
		return nil, fmt.Errorf("resolve thread: %w", err)
	}

	return &ResolveThreadResult{
		ThreadID:   strings.TrimSpace(response.ResolveReviewThread.Thread.ID),
		IsResolved: response.ResolveReviewThread.Thread.IsResolved,
	}, nil
}
