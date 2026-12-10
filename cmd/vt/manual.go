package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"veritrellis/internal/project"
)

func addManualEvidence(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt evidence add-manual", flag.ContinueOnError)
	flags.SetOutput(out)
	var review project.ManualReview
	flags.StringVar(&review.Requirement, "requirement", "", "imported requirement ID")
	flags.StringVar(&review.Criterion, "criterion", "", "criterion declared manual")
	flags.StringVar(&review.Author, "author", "", "review author")
	flags.StringVar(&review.Result, "result", "", "passed or failed")
	flags.StringVar(&review.Description, "description", "", "observations supporting the result")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional argument to vt evidence add-manual")
	}
	evidence, err := project.AddManualEvidence(ctx, root, review)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Manual review: %d\nResult: %s\nCommit: %s\n", evidence.ID, evidence.Result, evidence.Revision)
	return err
}
