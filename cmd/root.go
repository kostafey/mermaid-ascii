package cmd

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/render"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// Global flags
var Verbose bool
var Coords bool
var boxBorderPadding = 1
var paddingBetweenX = 5
var paddingBetweenY = 5
var graphDirection = "LR"
var useAscii = false
var maxWidth string
var layoutName string
var fromSyntax = "auto"
var diagnosticsFormat = "text"
var partial bool
var timeoutSeconds = 10.0
var verifyDrawing bool
var toFormat = "drawing"

// layoutEnv names the environment variable that sets the default layout.
const layoutEnv = "MERMAID_ASCII_LAYOUT"

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "mermaid-ascii",
	Short: "Generate ASCII diagrams from mermaid code.",
	Run: func(cmd *cobra.Command, args []string) {
		if Verbose {
			log.SetLevel(log.DebugLevel)
		} else {
			log.SetLevel(log.InfoLevel)
		}

		var mermaid []byte
		var err error

		filePath := cmd.Flag("file").Value.String()
		if filePath == "" || filePath == "-" {
			// Read from stdin
			mermaid, err = io.ReadAll(os.Stdin)
			if err != nil {
				log.Fatal("Failed to read from stdin: ", err)
				return
			}
		} else {
			// Read from file
			mermaid, err = os.ReadFile(filePath)
			if err != nil {
				log.Fatal("Failed to read mermaid file: ", err)
				return
			}
		}

		// Create render configuration from flags
		config, err := diagram.NewCLIConfig(
			useAscii,
			Coords,
			Verbose,
			boxBorderPadding,
			paddingBetweenX,
			paddingBetweenY,
			graphDirection,
		)
		if err != nil {
			log.Fatalf("Invalid configuration: %v", err)
		}
		config.MaxWidth, err = resolveMaxWidth(maxWidth, os.Stdout)
		if err != nil {
			log.Fatal(err)
		}
		config.Layout = chooseLayout(cmd.Flags().Changed("layout"), layoutName, os.Getenv(layoutEnv), fromSyntax, string(mermaid))
		config.From = fromSyntax
		config.To = toFormat
		config.Timeout = time.Duration(timeoutSeconds * float64(time.Second))
		config.Verify = verifyDrawing
		config.PaddingYDefault = !cmd.Flags().Changed("paddingY")
		if err := config.Validate(); err != nil {
			log.Fatalf("Invalid configuration: %v", err)
		}
		if diagnosticsFormat != "text" && diagnosticsFormat != "json" {
			log.Fatalf("invalid --diagnostics %q: use text or json", diagnosticsFormat)
		}

		// Render diagram (automatically detects type)
		report := render.Run(string(mermaid), config)
		report.Version = Version()
		if diagnosticsFormat == "json" {
			fmt.Fprintf(os.Stderr, "%s\n", report.JSON())
		} else {
			fmt.Fprint(os.Stderr, report.Text())
		}
		if report.Exit == render.ExitOK || report.Exit == render.ExitIncomplete && partial {
			fmt.Print(report.Output)
		}
		if report.Exit != render.ExitOK {
			os.Exit(report.Exit)
		}
	},
}

// chooseLayout is the layout to use: --layout when given, else the
// environment's default, else easy. DOT and Graph::Easy's notation are
// drawn only by the easy layout, so a default does not apply to them;
// --layout classic with them is refused by the renderer.
func chooseLayout(given bool, flag, env, from, input string) string {
	switch {
	case given:
		return flag
	case from == "dot" || from == "graph-easy" ||
		(from == "auto" || from == "") && render.DetectSyntax(input) != "mermaid":
		return ""
	case env != "":
		return env
	}
	return "easy"
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func resolveMaxWidth(value string, stdout *os.File) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}
	if strings.EqualFold(value, "auto") {
		if stdout == nil || !term.IsTerminal(int(stdout.Fd())) {
			return 0, fmt.Errorf("--max-width=auto requires stdout to be a terminal")
		}
		width, _, err := term.GetSize(int(stdout.Fd()))
		if err != nil || width <= 0 {
			return 0, fmt.Errorf("could not detect terminal width for --max-width=auto")
		}
		return width, nil
	}

	width, err := strconv.Atoi(value)
	if err != nil || width <= 0 {
		return 0, fmt.Errorf("invalid --max-width %q: use a positive number or auto", value)
	}
	return width, nil
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	rootCmd.SetVersionTemplate("mermaid-ascii {{.Version}}\n")
	rootCmd.PersistentFlags().BoolVarP(&Verbose, "verbose", "v", false, "Verbose output")
	rootCmd.PersistentFlags().BoolVarP(&useAscii, "ascii", "a", false, "Don't use extended character set")
	rootCmd.PersistentFlags().BoolVarP(&Coords, "coords", "c", false, "Show coordinates")
	rootCmd.PersistentFlags().IntVarP(&paddingBetweenX, "paddingX", "x", paddingBetweenX, "Horizontal space between nodes")
	rootCmd.PersistentFlags().IntVarP(&paddingBetweenY, "paddingY", "y", paddingBetweenY, "Vertical space between nodes; the easy layout uses 3 unless given")
	rootCmd.PersistentFlags().IntVarP(&boxBorderPadding, "borderPadding", "p", boxBorderPadding, "Padding between text and border")
	rootCmd.PersistentFlags().StringVar(&maxWidth, "max-width", "", "Maximum graph width in terminal columns (positive number or auto)")
	rootCmd.PersistentFlags().StringVar(&layoutName, "layout", "", "Graph layout: classic or easy (default $"+layoutEnv+", else easy; DOT and Graph::Easy are always easy)")
	rootCmd.PersistentFlags().StringVar(&fromSyntax, "from", fromSyntax, "Input syntax: mermaid, dot, graph-easy or auto")
	rootCmd.PersistentFlags().StringVar(&toFormat, "to", toFormat, "Output: drawing, or dot to write a graph as DOT instead of drawing it")
	rootCmd.PersistentFlags().StringVar(&diagnosticsFormat, "diagnostics", diagnosticsFormat, "Diagnostics on stderr: text, one per line, or json, one object")
	rootCmd.PersistentFlags().BoolVar(&partial, "partial", false, "Print the drawing even when an edge or label is missing from it (exit 4)")
	rootCmd.PersistentFlags().Float64Var(&timeoutSeconds, "timeout", timeoutSeconds, "Seconds the easy layout may take, 0 for no limit")
	rootCmd.PersistentFlags().BoolVar(&verifyDrawing, "verify", false, "Check the easy layout's drawing and report what is wrong in it (exit 2)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().StringP("file", "f", "", "Mermaid, DOT or Graph::Easy file to parse (use '-' for stdin)")
}
