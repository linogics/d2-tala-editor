package editor

import (
	"strings"

	"github.com/d2lang/d2/d2ast"
	"github.com/d2lang/d2/d2format"
	"github.com/d2lang/d2/d2graph"
)

// attrs returns the D2 attributes set on a shape or edge, keyed by their D2 path.
func attrs(a *d2graph.Attributes) map[string]string {
	m := map[string]string{}
	// Without a written label D2 shows the id, the UI shows that as a placeholder.
	if k := labelKey(a.Label); k != nil {
		m["label"] = a.Label.Value
		// labelTag is the raw block string tag ("md"), the UI writes it back as is.
		// "a: |md x| {...}" keeps the label in Primary, "a: |md x|" in Value.
		for _, v := range []d2ast.Scalar{k.Primary.Unbox(), k.Value.ScalarBox().Unbox()} {
			if bs, ok := v.(*d2ast.BlockString); ok {
				m["labelTag"] = bs.Tag
			}
		}
	}

	s := a.Style

	for k, v := range map[string]*d2graph.Scalar{
		"top": a.Top, "left": a.Left, "width": a.WidthAttr, "height": a.HeightAttr,
		"tooltip": a.Tooltip, "link": a.Link,
		"grid-rows": a.GridRows, "grid-columns": a.GridColumns, "grid-gap": a.GridGap,
		"vertical-gap": a.VerticalGap, "horizontal-gap": a.HorizontalGap,
		"style.fill": s.Fill, "style.stroke": s.Stroke, "style.stroke-width": s.StrokeWidth,
		"style.stroke-dash": s.StrokeDash, "style.border-radius": s.BorderRadius, "style.opacity": s.Opacity,
		"style.font-size": s.FontSize, "style.font-color": s.FontColor, "style.shadow": s.Shadow,
		"style.3d": s.ThreeDee, "style.multiple": s.Multiple, "style.bold": s.Bold, "style.italic": s.Italic,
		"style.underline": s.Underline, "style.double-border": s.DoubleBorder, "style.animated": s.Animated,
	} {
		// Layout fills defaults such as font-size without a MapKey, only keep what the source sets.
		if v != nil && v.MapKey != nil {
			m[k] = v.Value
		}
	}

	if len(a.Classes) > 0 {
		m["class"] = strings.Join(a.Classes, ";")
	}

	if a.Icon != nil {
		m["icon"] = a.Icon.String()
	}

	if a.NearKey != nil {
		m["near"] = d2format.Format(a.NearKey)
	}

	return m
}

func edgeAttrs(e *d2graph.Edge) map[string]string {
	m := attrs(&e.Attributes)

	for k, h := range map[string]*d2graph.Attributes{"source-arrowhead": e.SrcArrowhead, "target-arrowhead": e.DstArrowhead} {
		if h == nil {
			continue
		}

		if h.Shape.Value != "" {
			m[k+".shape"] = h.Shape.Value
		}

		if h.Label.Value != "" {
			m[k+".label"] = h.Label.Value
		}
	}

	return m
}
