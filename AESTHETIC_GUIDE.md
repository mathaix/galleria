# Prompt Universe - Aesthetic Guide
## "Precision Instrument for Constrained Creativity"

### Design Philosophy
Inspired by **Leica** and **Hasselblad** - legendary precision instruments where form follows function. Every element serves a purpose. The system is honest, transparent, and beautiful in its clarity.

---

## Target Audience

1. **Artists** - Exploring AI as a creative constraint system
2. **Collectors** - Appreciate scarcity, provenance, mathematical uniqueness
3. **Researchers** - Interested in combinatorics, constraint systems, generative art

**Desired Feel:** Highbrow, intellectual, precision craftsmanship

---

## Core Aesthetic Principles

### 1. **Precision Over Decoration**
- No unnecessary elements
- Every pixel serves a purpose
- Information is clear, never hidden
- Typography is crisp and exact

### 2. **System Transparency**
- Show the mathematics
- Expose the constraints
- Make the deck visible
- Combinatorics are celebrated, not hidden

### 3. **Timeless Quality**
- No trendy effects
- Classic color palette
- Lasting design choices
- Premium materials feel

### 4. **Functional Beauty**
- Beauty emerges from clarity
- Grid systems, alignment, rhythm
- Whitespace as a design element
- Proportional relationships

---

## Visual Language

### Color Palette

#### **Monochrome Foundation** (Leica-inspired)
```
Pure Black:    #000000  (primary surfaces, text)
Charcoal:      #1a1a1a  (secondary surfaces)
Steel Gray:    #666666  (tertiary text, dividers)
Light Gray:    #e5e5e5  (borders, backgrounds)
Pure White:    #ffffff  (primary background)
```

#### **Accent** (Leica Red Dot)
```
Precision Red: #e60000  (CTAs, active states, owned items)
Used sparingly - like the Leica red dot
```

#### **System Colors** (Technical/Informational)
```
Supply Green:  #00aa00  (available supply)
Warning Amber: #ff9500  (low supply)
Sold Out Gray: #999999  (depleted)
Mint Blue:     #0066ff  (minting states)
```

#### **Art Backgrounds** (Let artwork shine)
```
Gallery White: #fafafa  (for displaying images)
Mat Gray:      #f5f5f5  (subtle backgrounds)
```

---

## Typography

### **Primary Font: Helvetica Neue / Inter**
- Neutral, precise, timeless
- Used by Leica extensively
- Alternatives: Akkurat, Suisse Int'l, GT America

#### Hierarchy
```
H1: 48px, 300 weight, -0.02em tracking
H2: 32px, 400 weight, -0.01em tracking
H3: 24px, 500 weight, 0em tracking
Body: 16px, 400 weight, 0em tracking, 1.6 line height
Small: 14px, 400 weight, 0.01em tracking
Tiny: 12px, 500 weight, 0.02em tracking (all caps for labels)
```

### **Monospace: JetBrains Mono / SF Mono**
- For prompt templates, technical specs, serial numbers
- Clean, readable, modern monospace

#### Usage
```
Prompt Text:   16px, 400 weight
Serial Number: 14px, 600 weight, all caps
Combo Details: 14px, 400 weight
Code/JSON:     13px, 400 weight
```

---

## Grid System

### **8px Base Grid**
All spacing follows 8px increments: 8, 16, 24, 32, 40, 48, 64, 80, 96

### **Layout Grid**
- **Desktop**: 12 columns, 24px gutters, 80px margins
- **Tablet**: 8 columns, 16px gutters, 40px margins
- **Mobile**: 4 columns, 16px gutters, 24px margins

### **Golden Ratio** for image aspect ratios
- Scene cards: 1:1.618 (portrait)
- Edition display: 1:1 or 4:5 (photography standard)
- Hero images: 16:9

---

## Component Design

### **Cards** (Gallery/Museum style)

```
┌────────────────────────────────────┐
│                                    │
│        [IMAGE - centered]          │
│                                    │
│────────────────────────────────────│
│  SCENE TITLE                       │
│  by Designer Name                  │
│                                    │
│  Supply: 67/100    ████████░░      │
│  Combos: 150                       │
│────────────────────────────────────│
│                          [Explore] │
└────────────────────────────────────┘
```

**Specs:**
- Border: 1px solid #e5e5e5
- Shadow: None (or subtle: 0 1px 3px rgba(0,0,0,0.04))
- Padding: 24px
- Border radius: 0px (sharp corners) or 2px (barely visible)
- Hover: Border becomes #000000, no lift

### **Buttons**

#### Primary (Precision Red)
```
Background: #e60000
Text: #ffffff, 14px, 600 weight, 0.02em tracking, all caps
Padding: 12px 32px
Border: None
Border Radius: 0px
Hover: Background #cc0000
```

#### Secondary (Outlined)
```
Background: transparent
Text: #000000, 14px, 600 weight, 0.02em tracking, all caps
Border: 2px solid #000000
Padding: 10px 30px
Hover: Background #000000, Text #ffffff
```

#### Tertiary (Text only)
```
No background, no border
Text: #000000, underline on hover
```

### **Inputs**

```
┌────────────────────────────────────┐
│ LABEL (12px, all caps, gray)      │
│ ┌────────────────────────────────┐ │
│ │ Input text (16px)              │ │
│ └────────────────────────────────┘ │
└────────────────────────────────────┘
```

**Specs:**
- Border: 1px solid #e5e5e5
- Focus: Border becomes 2px solid #000000
- No shadows, no rounded corners
- Padding: 12px 16px
- Label: 12px, 600 weight, all caps, #666666

### **Supply Indicator** (Mathematical precision)

```
SUPPLY: 67/100 AVAILABLE
[████████████████████░░░░░░░░░░] 67%

Combinations: 150 unique
Entropy: 7.23 bits
```

**Display:**
- Progress bar: 4px height, no rounded edges
- Numbers: Tabular figures (monospace numbers)
- Show exact math: combinations, remaining, percentage

---

## Layout Examples

### **Home - Scene Discovery**

```
┌─────────────────────────────────────────────────────────────┐
│  PROMPT UNIVERSE                              [SIGN IN]      │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  SCENES                              [New] [Supply] [Sold]   │
│                                                              │
│  ┌───────────┐  ┌───────────┐  ┌───────────┐              │
│  │           │  │           │  │           │              │
│  │  [Image]  │  │  [Image]  │  │  [Image]  │              │
│  │           │  │           │  │           │              │
│  │───────────│  │───────────│  │───────────│              │
│  │ Title     │  │ Title     │  │ Title     │              │
│  │ 67/100    │  │ 12/50     │  │ SOLD OUT  │              │
│  └───────────┘  └───────────┘  └───────────┘              │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

**Notes:**
- Minimal header (logo + sign in)
- Large whitespace
- Grid is strict, aligned
- Filters are simple text buttons

---

### **Scene Detail - Information Architecture**

```
┌────────────────────────────────────────────────────────────────┐
│  ← SCENES                                         [SIGN IN]     │
├────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌──────────────────────┐  ┌──────────────────────────────┐   │
│  │                      │  │  REMBRANDT TRANSFORMATIONS    │   │
│  │                      │  │  Designer: @username          │   │
│  │                      │  │                               │   │
│  │   [Generated         │  │  Transform images through     │   │
│  │    Image]            │  │  classical art styles with    │   │
│  │                      │  │  constrained color palettes.  │   │
│  │                      │  │                               │   │
│  │                      │  │  SYSTEM PARAMETERS            │   │
│  │                      │  │  ─────────────────────────    │   │
│  │                      │  │  Supply:        100 editions  │   │
│  │   600 x 970px        │  │  Minted:        67 (67%)      │   │
│  │                      │  │  Available:     33            │   │
│  │                      │  │  Combinations:  150           │   │
│  └──────────────────────┘  │  Slots:         2 variables   │   │
│                            │  Mode:          img2img       │   │
│  TEMPLATE                  │                               │   │
│  ───────────────────────   │  [RENDER]      [MINT]         │   │
│  "Redraw this picture in   └──────────────────────────────┘   │
│  {style} with {3colors}"                                       │
│                                                                 │
├────────────────────────────────────────────────────────────────┤
│                                                                 │
│  MINTED EDITIONS                                 [View All]    │
│                                                                 │
│  ┌──────┐  ┌──────┐  ┌──────┐  ┌──────┐  ┌──────┐  ┌──────┐ │
│  │  #1  │  │  #2  │  │  #3  │  │  #4  │  │  #5  │  │  #6  │ │
│  │[img] │  │[img] │  │[img] │  │[img] │  │[img] │  │[img] │ │
│  │@user │  │@user │  │@user │  │@user │  │@user │  │@user │ │
│  └──────┘  └──────┘  └──────┘  └──────┘  └──────┘  └──────┘ │
│                                                                 │
└────────────────────────────────────────────────────────────────┘
```

**Information Hierarchy:**
1. Scene title + creator (most important)
2. Description (what it does)
3. System parameters (the math) - **key differentiator**
4. Actions (render, mint)
5. Template (technical detail)
6. Gallery (proof of the system)

---

### **Edition Detail - Technical Specification**

```
┌───────────────────────────────────────────────────────────┐
│  ← GALLERY                                                │
├───────────────────────────────────────────────────────────┤
│                                                            │
│  ┌──────────────────────┐  ┌────────────────────────────┐│
│  │                      │  │  EDITION #42                ││
│  │                      │  │  Rembrandt Transformations  ││
│  │                      │  │                             ││
│  │   [Full Size         │  │  OWNERSHIP                  ││
│  │    Generated         │  │  ─────────────────────      ││
│  │    Image]            │  │  Owner: @alice              ││
│  │                      │  │  Minted: 2024-01-05 14:32   ││
│  │                      │  │  Serial: 42/100             ││
│  │                      │  │                             ││
│  │                      │  │  GENERATION PARAMETERS      ││
│  │                      │  │  ─────────────────────      ││
│  │   1024 x 1656px      │  │  Template:                  ││
│  │   SHA256: a4f3...    │  │  "Redraw this picture in    ││
│  │                      │  │  {style} with {3colors}"    ││
│  └──────────────────────┘  │                             ││
│                            │  Combination:               ││
│  PROVENANCE                │  • style: Van Gogh style    ││
│  ─────────────────────     │  • 3colors: red,blue,gold   ││
│  Block: 67                 │                             ││
│  Hash: 0x4a2b...           │  Prompt Hash: b7e9...       ││
│  Deck Seed: f82c...        │                             ││
│                            │  [VIEW SCENE]               ││
│                            └────────────────────────────┘│
└───────────────────────────────────────────────────────────┘
```

**Show the machinery:**
- Serial number prominent
- Ownership clear
- Generation parameters exposed
- Provenance/hashes visible (crypto crowd)
- Exact timestamp
- Mathematical proof of uniqueness

---

## UI Patterns

### **Modals** (Instrument Panel)

```
┌─────────────────────────────────────┐
│  RENDER                         [×] │
├─────────────────────────────────────┤
│                                     │
│  ┌─────────────────────────────┐   │
│  │                             │   │
│  │   [Generated Image]         │   │
│  │                             │   │
│  │        Processing...        │   │
│  │                             │   │
│  └─────────────────────────────┘   │
│                                     │
│  GENERATED PROMPT                   │
│  ────────────────────────────       │
│  "Redraw this picture in Van Gogh   │
│  style with red, blue, gold"        │
│                                     │
│  COMBINATION                        │
│  ────────────────────────────       │
│  style:    Van Gogh style           │
│  3colors:  red, blue, gold          │
│                                     │
│  [REGENERATE]          [MINT THIS]  │
│                                     │
└─────────────────────────────────────┘
```

**Specs:**
- No rounded corners
- Clean dividers (1px lines)
- All caps labels
- Centered content
- Clear hierarchy

---

### **Create Scene - Step Interface**

```
┌─────────────────────────────────────────────────┐
│  CREATE SCENE                                   │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│  STEP 2 OF 4: TEMPLATE & CONSTRAINTS            │
├─────────────────────────────────────────────────┤
│                                                  │
│  PROMPT TEMPLATE                                 │
│  ┌────────────────────────────────────────────┐ │
│  │ Redraw this picture in {style} with        │ │
│  │ {3colors}                                  │ │
│  └────────────────────────────────────────────┘ │
│  Define slots using {slotName} syntax           │
│                                                  │
│  STYLE TAIL (OPTIONAL)                           │
│  ┌────────────────────────────────────────────┐ │
│  │ high quality, detailed, masterpiece        │ │
│  └────────────────────────────────────────────┘ │
│                                                  │
│  DETECTED SLOTS                                  │
│  ────────────────────────────────────────       │
│  • style     (1 instance)                        │
│  • 3colors   (1 instance)                        │
│                                                  │
│  SUPPLY CONSTRAINT                               │
│  ┌──────┐                                        │
│  │  100 │  Total editions to mint                │
│  └──────┘                                        │
│                                                  │
│  ⓘ Supply must be ≤ total combinations          │
│                                                  │
│                  [BACK]  [CANCEL]  [CONTINUE]    │
└─────────────────────────────────────────────────┘
```

**Mathematical language:**
- "Constraints" not "rules"
- "Parameters" not "settings"
- Show the system logic
- Clear validation

---

## Interactions & Animations

### **Principle: Precise, Not Playful**

❌ **Avoid:**
- Bouncy animations
- Confetti/celebration effects
- Wobbly transitions
- Excessive motion

✅ **Use:**
- Fade transitions (200ms ease-out)
- Subtle opacity changes
- Clean slide-ins (top/bottom, no diagonal)
- Mechanical precision

### **Timing**
```
Fast:    100ms (hover states)
Normal:  200ms (fades, reveals)
Slow:    300ms (panel slides)
Load:    800ms (skeleton → content)
```

### **Easing**
```
ease-out: All entrances
ease-in:  All exits
linear:   Loading indicators only
```

### **Hover States**
- Cards: Border color change (#e5e5e5 → #000000)
- Buttons: Background fill (no scale, no lift)
- Images: Slight opacity overlay (optional)

### **Loading States**
- Skeleton screens (gray blocks)
- Linear progress bars (no spinners)
- Text: "Processing..." (no dots animation)

---

## Photography/Image Display

### **Image Treatment** (Hasselblad-inspired)

1. **High Quality**: Always serve highest resolution possible
2. **Aspect Ratio**: Maintain original, never crop unexpectedly
3. **Borders**: Thin 1px border or none
4. **Background**: Neutral gray (#f5f5f5) behind images
5. **Zoom**: Enable click-to-zoom (lightbox)

### **Gallery Grid**
```
┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐
│     │ │     │ │     │ │     │
│ IMG │ │ IMG │ │ IMG │ │ IMG │
│     │ │     │ │     │ │     │
└─────┘ └─────┘ └─────┘ └─────┘
  #1      #2      #3      #4
```

- Consistent spacing (24px gutters)
- Square crops for grid (full size in detail)
- Serial number below, not overlaid
- Clean presentation

---

## Data Visualization

### **Supply Chart** (Show the Math)

```
SUPPLY STATUS
─────────────────────────────────────

[████████████████████░░░░░░░░░░] 67/100

Minted:     67 editions
Available:  33 editions
Progress:   67.00%

COMBINATORICS
─────────────────────────────────────

Total Combinations:  150
Supply:              100
Utilization:         66.67%
Entropy:             7.23 bits
```

**Precision:**
- Show exact numbers
- Tabular figures (monospace numbers)
- Percentages to 2 decimal places
- Mathematical terms (entropy, utilization)

---

## Copywriting Tone

### **Voice: Technical, Precise, Honest**

❌ **Avoid:**
- "Amazing!"
- "Cool!"
- Exclamation marks
- Hype language
- Marketing fluff

✅ **Use:**
- "Generate"
- "Mint"
- "Constrained"
- "System"
- "Parameters"
- "Provenance"
- Technical accuracy

### **Examples**

**Button text:**
- "RENDER" not "Try It!"
- "MINT EDITION" not "Get Yours!"
- "VIEW PARAMETERS" not "See Details"

**Descriptions:**
- "Transform images through constrained parameters"
- "67 of 100 editions minted (33 available)"
- "150 unique combinations, 100 edition supply"

**Errors:**
- "Supply depleted. All 100 editions minted."
- "Generation failed. Retry or contact support."

---

## Mobile Considerations

### **Maintain Precision**
- Same aesthetic, adapted not simplified
- Smaller text, same hierarchy
- Single column layouts
- Bigger tap targets (48px minimum)
- Less dense information

### **Gestures**
- Swipe for galleries
- Tap to expand details
- Pinch to zoom images
- Pull to refresh lists

---

## Accessibility

### **WCAG AA Compliance**
- Contrast: Black (#000) on white (#fff) = 21:1 ✓
- Text size: 16px minimum for body
- Focus indicators: 2px black outline
- Alt text: Descriptive for all images

### **Keyboard Navigation**
- Tab order logical
- Enter/Space activates
- Escape closes modals
- Arrow keys for galleries

---

## Reference Brands

### **Leica**
- leica-camera.com
- Clean, minimal
- Red dot accent
- Premium materials
- Swiss design

### **Hasselblad**
- hasselblad.com
- Scientific precision
- Technical specifications
- Photography-focused
- Scandinavian minimalism

### **Other Inspirations**
- **Art Blocks** - Generative art platform (system transparency)
- **Dieter Rams** - "Less but better"
- **Swiss Design** - Grid systems, typography
- **Bauhaus** - Form follows function
- **MOMA** - Gallery presentation

---

## Design System Summary

```
COLORS:     Monochrome + Precision Red
TYPOGRAPHY: Helvetica/Inter + Mono
GRID:       8px base, 12-column
CORNERS:    0px (sharp) or 2px maximum
SHADOWS:    Minimal or none
MOTION:     200ms ease-out
VOICE:      Technical, precise, honest
IMAGERY:    High quality, neutral backgrounds
DATA:       Always visible, mathematically precise
```

---

## Implementation Checklist

### **Phase 1: Foundation**
- [ ] Set up design tokens (colors, spacing, typography)
- [ ] Create base components (Button, Input, Card)
- [ ] Establish grid system
- [ ] Typography scale

### **Phase 2: Core Screens**
- [ ] Home / Scene Discovery
- [ ] Scene Detail
- [ ] Edition Detail
- [ ] Gallery views

### **Phase 3: Creator Tools**
- [ ] Create Scene flow (4 steps)
- [ ] My Scenes dashboard
- [ ] Preview/testing tools

### **Phase 4: Interactions**
- [ ] Render modal
- [ ] Mint flow
- [ ] My Collection
- [ ] Auth screens

### **Phase 5: Polish**
- [ ] Animations/transitions
- [ ] Loading states
- [ ] Error states
- [ ] Mobile optimization

---

## Next Steps

1. **Designer creates:**
   - Design tokens in Figma
   - Component library
   - 2-3 key screen mockups for approval

2. **Review with stakeholders:**
   - Does it feel highbrow/intellectual?
   - Appeals to artists, collectors, researchers?
   - Precision instrument feel?

3. **Develop:**
   - Set up Tailwind with custom config
   - Build component library in React
   - Implement screens

---

**This aesthetic positions Prompt Universe as a serious creative tool - not a game, not a gimmick, but a precision instrument for constrained creativity.**
