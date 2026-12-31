package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"veritrellis/internal/project"
)

func exportEvidence(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt evidence export", flag.ContinueOnError)
	flags.SetOutput(out)
	options := project.ExportOptions{Generator: "vt " + releaseVersion}
	flags.StringVar(&options.Revision, "revision", "HEAD", "commit whose evidence is exported")
	flags.StringVar(&options.Output, "output", "", "new ZIP file to create")
	flags.StringVar(&options.KeyEnv, "key-env", project.DefaultSigningKey, "environment variable holding the signing key")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || options.Output == "" {
		return errors.New("use vt evidence export --output <file> [--revision <revision>] [--key-env <name>]")
	}
	if options.KeyEnv == "" {
		return errors.New("--key-env requires an environment variable name")
	}
	options.Output = fromRoot(root, options.Output)
	result, err := project.ExportEvidence(ctx, root, options)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Bundle: %s\nCommit: %s\nSigner: %s\nAutomated evidence: %d\nManual reviews: %d\n",
		result.Output, result.Revision, result.Signer, result.Automated, result.Manual)
	if err == nil && result.Historical > 0 {
		_, err = fmt.Fprintf(out, "Historical only: %d (recorded by an older release and no longer current here)\n", result.Historical)
	}
	if err == nil && result.Skipped > 0 {
		_, err = fmt.Fprintf(out, "Skipped: %d (imported evidence or criteria without stable IDs)\n", result.Skipped)
	}
	return err
}

func importEvidence(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt evidence import", flag.ContinueOnError)
	flags.SetOutput(out)
	var options project.ImportOptions
	flags.BoolVar(&options.DryRun, "dry-run", false, "validate the bundle without recording evidence")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New("use vt evidence import [--dry-run] <bundle>")
	}
	options.Path = fromRoot(root, flags.Arg(0))
	result, err := project.ImportEvidence(ctx, root, options)
	if err != nil {
		return err
	}
	verb := "Imported"
	if result.DryRun {
		verb = "Would import"
	}
	_, err = fmt.Fprintf(out, "Commit: %s\nSigner: %s\nBundle: sha256:%s\n%s automated evidence: %d\n%s manual reviews: %d\nAlready present: %d\n",
		result.Revision, result.Signer, result.Bundle, verb, result.Automated, verb, result.Manual, result.Duplicates)
	if err == nil && result.DryRun {
		_, err = fmt.Fprintln(out, "Preview only. Run without --dry-run to record the evidence.")
	}
	return err
}

func generateSigningKey(root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt evidence keygen", flag.ContinueOnError)
	flags.SetOutput(out)
	output := flags.String("output", "", "new file for the private signing key")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *output == "" {
		return errors.New("use vt evidence keygen --output <file>")
	}
	private, public, err := project.GenerateSigningKey()
	if err != nil {
		return err
	}
	*output = fromRoot(root, *output)
	file, err := os.OpenFile(*output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := file.WriteString(private + "\n")
	if err := errors.Join(writeErr, file.Close()); err != nil {
		os.Remove(*output)
		return err
	}
	_, err = fmt.Fprintf(out, "Private key: %s (store it as a CI secret and never commit it)\nAdd the public key to %s:\n\n[evidence.trust.keys]\nsigner = %q\n",
		*output, project.ConfigFile, public)
	return err
}

// fromRoot resolves relative paths against the directory where vt was started.
func fromRoot(root, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(root, path)
}
