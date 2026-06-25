package youtube

import "context"

// Provider supplies the growth History for a target. It is the seam that lets
// the rest of the program stay identical whether the data comes from the live
// YouTube API (accumulated on disk) or from the offline demo generator — the
// same idea as the progress.Reporter seam between TUI and plain output.
type Provider interface {
	// Resolve turns raw user input (a URL, an @handle, or a bare id) into a
	// concrete Target, inferring whether it names a channel or a video.
	Resolve(ctx context.Context, input string) (Target, error)

	// History returns every snapshot known for the target, oldest first.
	History(ctx context.Context, t Target) (History, error)
}
