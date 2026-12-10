package pdfexport

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"
)

func coverArtLayoutEqual(a, b coverArtLayout) bool {
	return reflect.DeepEqual(a, b)
}

func coverArtStaysWithinArea(layout coverArtLayout) bool {
	for _, shape := range layout.Shapes {
		env := coverShapeEnvelope(shape)
		if env.x < layout.ArtArea.x || env.y < layout.ArtArea.y {
			return false
		}
		if env.x+env.w > layout.ArtArea.x+layout.ArtArea.w {
			return false
		}
		if env.y+env.h > layout.ArtArea.y+layout.ArtArea.h {
			return false
		}
	}
	return true
}

func coverArtRespectsLockup(layout coverArtLayout) bool {
	for _, shape := range layout.Shapes {
		if rectsIntersect(coverShapeEnvelope(shape), layout.LockupExclusion) {
			return false
		}
	}
	return true
}

func coverArtDiffers(a, b coverArtLayout) bool {
	return !reflect.DeepEqual(a, b)
}

func coverFamilyName(family coverCompositionFamily) string {
	switch family {
	case coverFamilyFrame:
		return "frame"
	case coverFamilyStack:
		return "stack"
	case coverFamilyHinge:
		return "hinge"
	default:
		return "island"
	}
}

func coverDirectionName(direction coverDirection) string {
	switch direction {
	case coverDirectionVertical:
		return "vertical"
	case coverDirectionHorizontal:
		return "horizontal"
	case coverDirectionDiagonal:
		return "diagonal"
	default:
		return "clustered"
	}
}

func coverShapeKindName(kind coverShapeKind) string {
	switch kind {
	case coverShapeRect:
		return "rect"
	case coverShapeCircle:
		return "circle"
	case coverShapeCroppedCircle:
		return "cropped-circle"
	default:
		return "stepped"
	}
}

func coverTextureCount(layout coverArtLayout) int {
	seen := map[coverTextureKind]struct{}{}
	for _, shape := range layout.Shapes {
		if shape.Texture == coverTextureNone {
			continue
		}
		seen[shape.Texture] = struct{}{}
	}
	return len(seen)
}

func coverPrimitiveMixSignature(layout coverArtLayout) string {
	parts := map[string]struct{}{}
	for _, shape := range layout.Shapes {
		parts[coverShapeKindName(shape.Kind)] = struct{}{}
	}

	keys := make([]string, 0, len(parts))
	for key := range parts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return strings.Join(keys, "+")
}

func coverRotationSignature(layout coverArtLayout) string {
	parts := make([]string, 0, len(layout.Shapes))
	for _, shape := range layout.Shapes {
		parts = append(parts, fmt.Sprintf("%.1f", shape.Rotate))
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}

func coverRotationPolaritySignature(layout coverArtLayout) string {
	hasPos := false
	hasNeg := false
	for _, shape := range layout.Shapes {
		if shape.Rotate > 0 {
			hasPos = true
		}
		if shape.Rotate < 0 {
			hasNeg = true
		}
	}
	switch {
	case hasPos && hasNeg:
		return "mixed"
	case hasPos:
		return "positive"
	case hasNeg:
		return "negative"
	default:
		return "flat"
	}
}

func coverArtInkBounds(layout coverArtLayout) rectMM {
	if len(layout.Shapes) == 0 {
		return rectMM{}
	}

	minX := math.MaxFloat64
	minY := math.MaxFloat64
	maxX := 0.0
	maxY := 0.0
	for _, shape := range layout.Shapes {
		env := coverShapeEnvelope(shape)
		minX = min(minX, env.x)
		minY = min(minY, env.y)
		maxX = max(maxX, env.x+env.w)
		maxY = max(maxY, env.y+env.h)
	}
	return rectMM{x: minX, y: minY, w: maxX - minX, h: maxY - minY}
}

func coverInkAspectBucket(layout coverArtLayout) coverAspectBucket {
	bounds := coverArtInkBounds(layout)
	if bounds.w <= 0 || bounds.h <= 0 {
		return coverAspectCompact
	}

	if bounds.h/bounds.w >= 1.28 {
		return coverAspectTall
	}
	if bounds.w/bounds.h >= 1.28 {
		return coverAspectWide
	}

	centerX := bounds.x + bounds.w*0.5
	centerY := bounds.y + bounds.h*0.5
	artCenterX := layout.ArtArea.x + layout.ArtArea.w*0.5
	artCenterY := layout.ArtArea.y + layout.ArtArea.h*0.5
	offset := math.Hypot(centerX-artCenterX, centerY-artCenterY)
	if offset > min(layout.ArtArea.w, layout.ArtArea.h)*0.12 {
		return coverAspectOffset
	}
	return coverAspectCompact
}

func coverAspectBucketName(bucket coverAspectBucket) string {
	switch bucket {
	case coverAspectTall:
		return "tall"
	case coverAspectWide:
		return "wide"
	case coverAspectOffset:
		return "offset"
	default:
		return "compact"
	}
}
