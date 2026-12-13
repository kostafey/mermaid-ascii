package render

import (
	"fmt"
	"strings"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/er"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graph"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/sequence"
)

func DiagramFactory(input string) (diagram.Diagram, error) {
	input = strings.TrimSpace(input)

	if sequence.IsSequenceDiagram(input) {
		return &SequenceDiagram{}, nil
	}

	if er.IsErDiagram(input) {
		return &ErDiagram{}, nil
	}

	lines := strings.Split(input, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "%%") {
			continue
		}
		if strings.HasPrefix(trimmed, "graph ") || strings.HasPrefix(trimmed, "flowchart ") {
			return &GraphDiagram{}, nil
		}
		if !strings.HasPrefix(trimmed, "%%") {
			return &GraphDiagram{}, nil
		}
	}

	return &GraphDiagram{}, nil
}

type SequenceDiagram struct {
	parsed *sequence.SequenceDiagram
}

func (sd *SequenceDiagram) Parse(input string) error {
	parsed, err := sequence.Parse(input)
	if err != nil {
		return err
	}
	sd.parsed = parsed
	return nil
}

func (sd *SequenceDiagram) Render(config *diagram.Config) (string, error) {
	if sd.parsed == nil {
		return "", fmt.Errorf("sequence diagram not parsed: call Parse() before Render()")
	}
	return sequence.Render(sd.parsed, config)
}

func (sd *SequenceDiagram) Type() string {
	return "sequence"
}

type GraphDiagram struct {
	model       *graphmodel.Model
	widthStatus WidthStatus
}

func (gd *GraphDiagram) Parse(input string) error {
	properties, err := graph.Parse(input, "cli")
	if err != nil {
		return err
	}
	model := properties.Model()
	gd.model = &model
	return nil
}

func (gd *GraphDiagram) Render(config *diagram.Config) (string, error) {
	if gd.model == nil {
		return "", fmt.Errorf("graph diagram not parsed: call Parse() before Render()")
	}

	if config == nil {
		config = diagram.DefaultConfig()
	}
	if config.Layout == "easy" {
		r := layoutEasy(*gd.model, nil, config)
		gd.widthStatus = WidthStatus{Requested: config.MaxWidth > 0, Limit: config.MaxWidth, Width: r.Width}
		gd.widthStatus.Met = !gd.widthStatus.Requested || r.Width <= config.MaxWidth
		if r.Exit != ExitOK {
			return "", fmt.Errorf("%s", strings.TrimSpace(r.Text()))
		}
		return r.Output + "\n", nil
	}
	layout, err := graphLayout(config.Layout)
	if err != nil {
		return "", err
	}

	gd.widthStatus = WidthStatus{Requested: config.MaxWidth > 0, Limit: config.MaxWidth}
	options := graphOptions(config)
	placed, _ := layout.Place(*gd.model, options)
	output := placed.Text
	gd.widthStatus.Width = displayWidth(output)
	gd.widthStatus.Met = !gd.widthStatus.Requested || gd.widthStatus.Width <= gd.widthStatus.Limit
	if gd.widthStatus.Requested && !gd.widthStatus.Met {
		options.PaddingX = 1
		options.PaddingY = 1
		placed, _ = layout.Place(*gd.model, options)
		output = placed.Text
		gd.widthStatus.Compacted = true
		gd.widthStatus.Width = displayWidth(output)
		gd.widthStatus.Met = gd.widthStatus.Width <= gd.widthStatus.Limit
	}

	return output, nil
}

// graphLayout returns the layout config.Layout names.
func graphLayout(name string) (graphmodel.Layout, error) {
	switch name {
	case "", "classic":
		return graph.Classic{}, nil
	default:
		return nil, fmt.Errorf("unknown graph layout %q", name)
	}
}

// graphOptions takes the layout settings from config.
func graphOptions(config *diagram.Config) graphmodel.Options {
	styleType := config.StyleType
	if styleType == "" {
		styleType = "cli" // what Parse was given
	}
	return graphmodel.Options{
		PaddingX:      config.PaddingBetweenX,
		PaddingY:      config.PaddingBetweenY,
		BorderPadding: config.BoxBorderPadding,
		ASCII:         config.UseAscii,
		StyleType:     styleType,
		MaxWidth:      config.MaxWidth,
		ShowCoords:    config.ShowCoords,
	}
}

func (gd *GraphDiagram) WidthStatus() WidthStatus {
	return gd.widthStatus
}

func (gd *GraphDiagram) Type() string {
	return "graph"
}

// ErDiagram adapts the er package to the Diagram interface.
type ErDiagram struct {
	parsed *er.ErDiagram
}

func (d *ErDiagram) Parse(input string) error {
	parsed, err := er.Parse(input)
	if err != nil {
		return err
	}
	d.parsed = parsed
	return nil
}

func (d *ErDiagram) Render(config *diagram.Config) (string, error) {
	if d.parsed == nil {
		return "", fmt.Errorf("er diagram not parsed: call Parse() before Render()")
	}
	return er.Render(d.parsed, config.UseAscii), nil
}

func (d *ErDiagram) Type() string { return "er" }
