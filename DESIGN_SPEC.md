# Prompt Universe - UI/UX Design Specification

## Overview
Prompt Universe is a creative game where Designers create "Scenes" (constrained prompt templates) and Players generate images by playing with those templates. Players can freely generate images or mint scarce, unique editions.

**Core Philosophy**: Make constrained prompt poetry feel like a game with a consistent rhythm and surprising outcomes.

---

## User Personas

### Designer
- Creates Scenes with aesthetic constraints
- Uploads their own images (optional)
- Sets vocabulary for prompt slots
- Previews outputs before publishing

### Player
- Explores and discovers Scenes
- Generates images freely (unlimited)
- Mints scarce editions to own
- Views their collection

---

## Screen Inventory

### Public Screens (No Auth Required)
1. Home / Scene Discovery
2. Scene Detail Page
3. Scene Gallery (Minted Editions)
4. Edition Detail View

### Designer Screens (Auth Required)
5. Create Scene - Step 1: Basic Info
6. Create Scene - Step 2: Template & Slots
7. Create Scene - Step 3: Vocabulary Upload
8. Create Scene - Step 4: Preview & Publish
9. My Scenes (Designer Dashboard)

### Player Screens (Auth Required)
10. My Collection (Owned Editions)
11. Play Screen (Generate/Render)
12. Mint Confirmation
13. Minting Success

### Auth Screens
14. Sign In / Sign Up

---

## Detailed Screen Specifications

---

## 1. Home / Scene Discovery

**Purpose**: Browse and discover published Scenes

### Layout
```
┌─────────────────────────────────────────────┐
│  🎨 Prompt Universe         [Sign In]       │
├─────────────────────────────────────────────┤
│                                             │
│  Discover Scenes                            │
│  Turn constraints into art                  │
│                                             │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐ │
│  │  Scene   │  │  Scene   │  │  Scene   │ │
│  │  Card 1  │  │  Card 2  │  │  Card 3  │ │
│  │          │  │          │  │          │ │
│  │ [Hero    │  │ [Hero    │  │ [Hero    │ │
│  │  Image]  │  │  Image]  │  │  Image]  │ │
│  │          │  │          │  │          │ │
│  │ Title    │  │ Title    │  │ Title    │ │
│  │ by @user │  │ by @user │  │ by @user │ │
│  │ 50/100   │  │ 12/50    │  │ SOLD OUT │ │
│  └──────────┘  └──────────┘  └──────────┘ │
│                                             │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐ │
│  │  Scene   │  │  Scene   │  │  Scene   │ │
│  │  Card 4  │  │  Card 5  │  │  Card 6  │ │
│  └──────────┘  └──────────┘  └──────────┘ │
│                                             │
│            [Load More]                      │
└─────────────────────────────────────────────┘
```

### Scene Card Components
- **Hero Image**: First minted edition or preview image
- **Title**: Scene name (e.g., "Rembrandt Transformations")
- **Creator**: @username with avatar
- **Supply Status**: "50/100 available" or "SOLD OUT" badge
- **Hover State**: Subtle lift/shadow effect
- **Click**: Navigate to Scene Detail

### States
- **Loading**: Skeleton cards
- **Empty**: "No scenes yet. Be the first to create one!"
- **Error**: "Unable to load scenes. Try again."

### Notes for Designer
- Grid should be responsive (3 cols desktop, 2 tablet, 1 mobile)
- Cards should feel like collectible trading cards
- Use subtle animations for hover states
- Consider filters: "New", "Hot", "Sold Out", "Available"

---

## 2. Scene Detail Page

**Purpose**: View Scene info, play (render), mint editions, see gallery

### Layout
```
┌─────────────────────────────────────────────────────────┐
│  ← Back to Scenes                    [Sign In]          │
├─────────────────────────────────────────────────────────┤
│                                                          │
│  ┌────────────────────┐  ┌─────────────────────────┐   │
│  │                    │  │  Rembrandt               │   │
│  │   Preview/Last     │  │  Transformations         │   │
│  │   Generated        │  │  by @designer            │   │
│  │   Image            │  │                          │   │
│  │   (Large)          │  │  Transform any image     │   │
│  │                    │  │  into masterpieces using │   │
│  │                    │  │  classic art styles.     │   │
│  │                    │  │                          │   │
│  │                    │  │  📊 Supply: 67/100       │   │
│  │                    │  │  🎨 Style: img2img       │   │
│  └────────────────────┘  │                          │   │
│                          │  [🎲 Play] [⭐ Mint]     │   │
│  "Redraw this picture    │                          │   │
│   in {style} with        │                          │   │
│   {3colors}"             └─────────────────────────┘   │
│                                                          │
├─────────────────────────────────────────────────────────┤
│                                                          │
│  Gallery - Minted Editions                              │
│                                                          │
│  ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐     │
│  │ #1  │ │ #2  │ │ #3  │ │ #4  │ │ #5  │ │ #6  │     │
│  │[img]│ │[img]│ │[img]│ │[img]│ │[img]│ │[img]│     │
│  │@usr │ │@usr │ │@usr │ │@usr │ │@usr │ │@usr │     │
│  └─────┘ └─────┘ └─────┘ └─────┘ └─────┘ └─────┘     │
│                                                          │
│  ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐     │
│  │ #7  │ │ #8  │ │ #9  │ │ #10 │ │ #11 │ │ #12 │     │
│  └─────┘ └─────┘ └─────┘ └─────┘ └─────┘ └─────┘     │
│                                                          │
│                    [Load More]                           │
└─────────────────────────────────────────────────────────┘
```

### Key Components

#### Hero Section
- **Large Image Area**: Shows last generated or preview
- **Scene Info Card**: Title, creator, description, supply
- **Template Display**: Shows prompt template with slot names highlighted
- **Action Buttons**:
  - **🎲 Play**: Primary button (always available)
  - **⭐ Mint**: Secondary button (disabled if sold out or not signed in)

#### Supply Indicator
- Visual progress bar: `[████████░░] 67/100`
- Color coding:
  - Green: >50% available
  - Yellow: 20-50% available
  - Red: <20% available
  - Gray: SOLD OUT

#### Gallery Section
- Grid of minted editions (serial order)
- Each card shows:
  - Serial number (#1, #2, etc.)
  - Generated image
  - Owner username
  - Click to view Edition Detail

### States
- **Play Loading**: Show spinner on image area
- **Mint Loading**: Disable button, show "Minting..."
- **Sold Out**: Disable mint button, show "SOLD OUT" badge
- **Unauthenticated**: Show "Sign in to mint" on hover

### Interactions
- **Click Play**: Opens Play Modal (see Screen 11)
- **Click Mint**: Opens Mint Confirmation (see Screen 12)
- **Click Gallery Item**: Navigate to Edition Detail

---

## 3. Scene Gallery (Full View)

**Purpose**: Browse all minted editions for a Scene

### Layout
```
┌─────────────────────────────────────────────┐
│  Rembrandt Transformations - Gallery       │
│  ← Back to Scene                            │
├─────────────────────────────────────────────┤
│                                             │
│  Showing 1-24 of 67 editions                │
│                                             │
│  ┌────────┐ ┌────────┐ ┌────────┐ ┌───────┐│
│  │ #1     │ │ #2     │ │ #3     │ │ #4    ││
│  │        │ │        │ │        │ │       ││
│  │ [Image]│ │ [Image]│ │ [Image]│ │[Image]││
│  │        │ │        │ │        │ │       ││
│  │ by     │ │ by     │ │ by     │ │ by    ││
│  │ @user1 │ │ @user2 │ │ @user3 │ │@user4 ││
│  └────────┘ └────────┘ └────────┘ └───────┘│
│                                             │
│  [Continue grid...]                         │
│                                             │
│           [← Prev] Page 1/3 [Next →]       │
└─────────────────────────────────────────────┘
```

### Components
- Serial number badge (prominent)
- Square image card
- Owner info
- Pagination controls

### Notes
- Use infinite scroll OR pagination
- Keep aspect ratio consistent
- Show ownership status (owned by you = special badge)

---

## 4. Edition Detail View

**Purpose**: View a specific minted edition with full details

### Layout
```
┌─────────────────────────────────────────────────────┐
│  ← Back to Gallery                                  │
├─────────────────────────────────────────────────────┤
│                                                      │
│  ┌─────────────────────┐  ┌───────────────────────┐│
│  │                     │  │  Edition #42          ││
│  │                     │  │  Rembrandt            ││
│  │   Full Size         │  │  Transformations      ││
│  │   Generated         │  │                       ││
│  │   Image             │  │  ✨ Owned by @alice   ││
│  │                     │  │                       ││
│  │                     │  │  🎨 Prompt:           ││
│  │                     │  │  "Redraw this picture ││
│  │                     │  │  in Van Gogh style    ││
│  │                     │  │  with red, blue, gold"││
│  │                     │  │                       ││
│  │                     │  │  Combo:               ││
│  │                     │  │  • style: Van Gogh    ││
│  │                     │  │  • colors: red, blue, ││
│  └─────────────────────┘  │           gold        ││
│                           │                       ││
│                           │  Minted: 2 days ago   ││
│                           │                       ││
│                           │  [View Scene]         ││
│                           └───────────────────────┘│
└─────────────────────────────────────────────────────┘
```

### Components
- **Large Image**: Zoomable or lightbox
- **Edition Info**:
  - Serial number (prominent)
  - Scene title (link)
  - Owner (link to profile - future)
  - Mint timestamp
- **Prompt Details**:
  - Full filled template
  - Slot combination breakdown
- **Actions**:
  - View Scene (navigate to Scene Detail)
  - Download Image (future)
  - Transfer (future)

### States
- **You Own This**: Show "✨ You own this!" badge
- **Processing**: If status is PROCESSING, show loader
- **Render Failed**: Show error state with retry option

---

## 5-8. Create Scene Flow (Designer)

**Purpose**: Multi-step wizard to create and publish a Scene

---

### Step 1: Basic Info

```
┌─────────────────────────────────────────────┐
│  Create a Scene (Step 1 of 4)              │
├─────────────────────────────────────────────┤
│                                             │
│  Basic Information                          │
│                                             │
│  Title *                                    │
│  ┌───────────────────────────────────────┐ │
│  │ Rembrandt Transformations             │ │
│  └───────────────────────────────────────┘ │
│                                             │
│  Description                                │
│  ┌───────────────────────────────────────┐ │
│  │ Transform any image into classic art  │ │
│  │ masterpieces using various styles     │ │
│  │ and color palettes.                   │ │
│  └───────────────────────────────────────┘ │
│                                             │
│  Base Image (Optional)                      │
│  ┌─────────────────────────────────┐       │
│  │  [📤 Upload Image]              │       │
│  │  or provide URL                 │       │
│  │                                 │       │
│  │  ⓘ Upload YOUR OWN image for   │       │
│  │    img2img mode. Leave empty    │       │
│  │    for text-only generation.    │       │
│  └─────────────────────────────────┘       │
│                                             │
│                         [Cancel] [Next →]   │
└─────────────────────────────────────────────┘
```

### Components
- Text input: Title (required, max 200 chars)
- Textarea: Description (optional, max 1000 chars)
- Image uploader:
  - Drag & drop zone
  - File picker
  - URL input option
  - Preview thumbnail once uploaded
  - Info tooltip about copyright

---

### Step 2: Template & Slots

```
┌─────────────────────────────────────────────────┐
│  Create a Scene (Step 2 of 4)                  │
│  [1]━━[2]━━━[3]━━━[4]  (Progress indicator)    │
├─────────────────────────────────────────────────┤
│                                                 │
│  Prompt Template                                │
│                                                 │
│  Template *                                     │
│  ┌─────────────────────────────────────────┐   │
│  │ Redraw this picture in {style} with     │   │
│  │ {3colors}                               │   │
│  └─────────────────────────────────────────┘   │
│  Use {slotName} to create slots                 │
│                                                 │
│  Style Tail (Optional)                          │
│  ┌─────────────────────────────────────────┐   │
│  │ high quality, detailed, masterpiece     │   │
│  └─────────────────────────────────────────┘   │
│  Added to end of every prompt                   │
│                                                 │
│  Detected Slots:                                │
│  ┌───────────────────────────────────────────┐ │
│  │ • style     (1 slot)                      │ │
│  │ • 3colors   (1 slot)                      │ │
│  └───────────────────────────────────────────┘ │
│                                                 │
│  Supply *                                       │
│  ┌─────┐                                        │
│  │ 100 │ Total editions                         │
│  └─────┘                                        │
│                                                 │
│                      [← Back] [Cancel] [Next →]│
└─────────────────────────────────────────────────┘
```

### Components
- **Template Input**: Textarea with syntax highlighting for `{slots}`
- **Style Tail**: Optional text appended to prompts
- **Slot Detection**: Auto-detected from template, shown in list
- **Supply Input**: Number input (min: 1, max: 10000)
- **Real-time Validation**: Show errors if slots malformed

---

### Step 3: Vocabulary

```
┌─────────────────────────────────────────────────┐
│  Create a Scene (Step 3 of 4)                  │
│  [1]━━[2]━━[3]━━━[4]                           │
├─────────────────────────────────────────────────┤
│                                                 │
│  Slot Vocabularies                              │
│                                                 │
│  Define words for each slot. The system will    │
│  generate all unique combinations.              │
│                                                 │
│  ┌───────────────────────────────────────────┐ │
│  │ Slot: style                               │ │
│  │                                           │ │
│  │ Words (one per line):                     │ │
│  │ ┌───────────────────────────────────┐    │ │
│  │ │ Rembrandt style                   │    │ │
│  │ │ Van Gogh style                    │    │ │
│  │ │ Picasso style                     │    │ │
│  │ │ Monet style                       │    │ │
│  │ │ Dali style                        │    │ │
│  │ └───────────────────────────────────┘    │ │
│  │ Count: 5 words                            │ │
│  └───────────────────────────────────────────┘ │
│                                                 │
│  ┌───────────────────────────────────────────┐ │
│  │ Slot: 3colors                             │ │
│  │                                           │ │
│  │ Words (one per line):                     │ │
│  │ ┌───────────────────────────────────┐    │ │
│  │ │ red, blue, gold                   │    │ │
│  │ │ green, purple, silver             │    │ │
│  │ │ black, white, crimson             │    │ │
│  │ └───────────────────────────────────┘    │ │
│  │ Count: 3 words                            │ │
│  └───────────────────────────────────────────┘ │
│                                                 │
│  📊 Total Combinations: 15                      │
│     Supply: 100 ⚠️ Warning: Not enough combos! │
│                                                 │
│  OR [📤 Upload JSON]                           │
│                                                 │
│                      [← Back] [Cancel] [Next →]│
└─────────────────────────────────────────────────┘
```

### Components
- **Per-Slot Input**: One textarea per detected slot
- **Real-time Count**: Show word count
- **Combination Calculator**: Show total unique combos
- **Validation**:
  - Error if combos < supply
  - Warning if combos >> supply
- **JSON Upload**: Alternative for advanced users

---

### Step 4: Preview & Publish

```
┌─────────────────────────────────────────────────┐
│  Create a Scene (Step 4 of 4)                  │
│  [1]━━[2]━━[3]━━[4]                            │
├─────────────────────────────────────────────────┤
│                                                 │
│  Preview & Test                                 │
│                                                 │
│  ┌─────────────────┐  ┌─────────────────────┐  │
│  │                 │  │ Sample Prompt #1:   │  │
│  │  Preview        │  │                     │  │
│  │  Image          │  │ "Redraw this picture│  │
│  │  (Generated)    │  │ in Rembrandt style  │  │
│  │                 │  │ with red, blue,     │  │
│  │  [Regenerating] │  │ gold"               │  │
│  │                 │  │                     │  │
│  │                 │  │ [🔄 Generate Again] │  │
│  └─────────────────┘  └─────────────────────┘  │
│                                                 │
│  Scene Summary:                                 │
│  • Title: Rembrandt Transformations             │
│  • Supply: 100 editions                         │
│  • Combinations: 15 unique                      │
│  • Mode: Image-to-image                         │
│                                                 │
│  ⚠️ Once published, the Scene cannot be edited. │
│                                                 │
│               [← Back] [Save Draft] [Publish]   │
└─────────────────────────────────────────────────┘
```

### Components
- **Preview Area**: Generate sample images with random combos
- **Regenerate Button**: Try different random combos
- **Scene Summary**: Recap all settings
- **Warning Message**: Clarify publishing is final
- **Actions**:
  - Save Draft: Save as DRAFT status
  - Publish: Publish to public (requires confirmation)

---

## 9. My Scenes (Designer Dashboard)

**Purpose**: Manage all your created Scenes

```
┌─────────────────────────────────────────────────┐
│  My Scenes                     [+ Create Scene] │
├─────────────────────────────────────────────────┤
│                                                 │
│  [Published] [Drafts]                           │
│                                                 │
│  ┌───────────────────────────────────────────┐ │
│  │ Rembrandt Transformations    ● PUBLISHED  │ │
│  │ ┌────────┐                                │ │
│  │ │[Image] │  67/100 minted                 │ │
│  │ └────────┘  Created 5 days ago            │ │
│  │             [View] [Gallery]              │ │
│  └───────────────────────────────────────────┘ │
│                                                 │
│  ┌───────────────────────────────────────────┐ │
│  │ Abstract Landscapes          ○ DRAFT      │ │
│  │ ┌────────┐                                │ │
│  │ │[Image] │  Not published                 │ │
│  │ └────────┘  Created 2 hours ago           │ │
│  │             [Edit] [Delete] [Publish]     │ │
│  └───────────────────────────────────────────┘ │
│                                                 │
└─────────────────────────────────────────────────┘
```

### Components
- **Tabs**: Published vs Drafts
- **Scene Cards**: Show title, status, mint progress, actions
- **Quick Actions**:
  - Published: View, Gallery, Analytics (future)
  - Draft: Edit, Delete, Publish

---

## 10. My Collection (Player)

**Purpose**: View all owned editions

```
┌─────────────────────────────────────────────────┐
│  My Collection                                  │
├─────────────────────────────────────────────────┤
│                                                 │
│  You own 12 editions from 5 scenes              │
│                                                 │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐       │
│  │ Edition  │ │ Edition  │ │ Edition  │       │
│  │ #42      │ │ #7       │ │ #103     │       │
│  │          │ │          │ │          │       │
│  │ [Image]  │ │ [Image]  │ │ [Image]  │       │
│  │          │ │          │ │          │       │
│  │ Scene A  │ │ Scene B  │ │ Scene C  │       │
│  └──────────┘ └──────────┘ └──────────┘       │
│                                                 │
│  [Continue grid...]                             │
│                                                 │
└─────────────────────────────────────────────────┘
```

### Components
- Edition cards with serial number
- Scene title (clickable)
- Grid layout (responsive)
- Empty state: "No editions yet. Start minting!"

---

## 11. Play Modal (Generate/Render)

**Purpose**: Generate free renders without consuming supply

```
┌───────────────────────────────────────┐
│  🎲 Play - Rembrandt Transformations  │
├───────────────────────────────────────┤
│                                       │
│  ┌─────────────────────────────────┐ │
│  │                                 │ │
│  │     [Generated Image]           │ │
│  │                                 │ │
│  │     (Large preview)             │ │
│  │                                 │ │
│  └─────────────────────────────────┘ │
│                                       │
│  Prompt: "Redraw this picture in      │
│  Van Gogh style with green, purple,   │
│  silver"                              │
│                                       │
│  Combo:                               │
│  • style: Van Gogh style              │
│  • 3colors: green, purple, silver     │
│                                       │
│  [🎲 Generate Again]  [⭐ Mint This]  │
│                                       │
│  [Close]                              │
└───────────────────────────────────────┘
```

### Components
- Large generated image
- Prompt text
- Slot combination breakdown
- Actions:
  - Generate Again: New random combo
  - Mint This: Convert to scarce edition (if signed in & available)
  - Close: Return to Scene

### States
- **Generating**: Show loading spinner on image
- **Error**: Show error message with retry
- **Success**: Show image + prompt

---

## 12. Mint Confirmation Modal

**Purpose**: Confirm minting action

```
┌───────────────────────────────────┐
│  ⭐ Mint Edition                  │
├───────────────────────────────────┤
│                                   │
│  You're about to mint edition     │
│  #68 from "Rembrandt              │
│  Transformations"                 │
│                                   │
│  This edition will be:            │
│  ✓ Unique (never repeated)        │
│  ✓ Owned by you                   │
│  ✓ Viewable by everyone           │
│                                   │
│  Remaining supply: 32/100         │
│                                   │
│  ⓘ This action cannot be undone   │
│                                   │
│  [Cancel]          [Confirm Mint] │
└───────────────────────────────────┘
```

### Components
- Clear confirmation message
- Edition details
- Supply status
- Warning about finality
- Confirm/Cancel buttons

---

## 13. Minting Success

**Purpose**: Show successful mint

```
┌───────────────────────────────────┐
│  ✨ Edition Minted!               │
├───────────────────────────────────┤
│                                   │
│  ┌─────────────────────────────┐ │
│  │                             │ │
│  │   [Generated Image]         │ │
│  │                             │ │
│  └─────────────────────────────┘ │
│                                   │
│  Congratulations! You now own     │
│  Edition #68                      │
│                                   │
│  [View Edition] [My Collection]   │
│  [Back to Scene]                  │
│                                   │
└───────────────────────────────────┘
```

### Components
- Success animation/confetti (optional)
- Generated image
- Edition number
- Action buttons

### States
- **Processing**: Show "Generating your edition..."
- **Render Failed**: Show error but edition reserved

---

## 14. Sign In / Sign Up

**Purpose**: Authentication

```
┌─────────────────────────────────┐
│  Welcome to Prompt Universe     │
├─────────────────────────────────┤
│                                 │
│  Sign In                        │
│                                 │
│  Email                          │
│  ┌───────────────────────────┐ │
│  │                           │ │
│  └───────────────────────────┘ │
│                                 │
│  Password                       │
│  ┌───────────────────────────┐ │
│  │ •••••••••                 │ │
│  └───────────────────────────┘ │
│                                 │
│  [Sign In]                      │
│                                 │
│  Don't have an account?         │
│  [Sign Up]                      │
│                                 │
└─────────────────────────────────┘
```

### Notes
- Simple email/password for MVP
- Consider OAuth (Google, etc.) for future
- Sign Up flow similar

---

## Key Interactions & Animations

### Recommended Animations
1. **Card Hover**: Subtle lift + shadow
2. **Button Press**: Scale down slightly
3. **Image Load**: Blur-up or fade in
4. **Success**: Confetti or sparkle effect
5. **Supply Bar**: Animate fill
6. **Modal**: Fade in backdrop + slide up content

### Loading States
- **Skeleton Screens**: For initial page loads
- **Spinners**: For actions (generate, mint)
- **Progress Bars**: For multi-step uploads

### Error States
- **Inline Errors**: Form validation
- **Toast Notifications**: Network errors
- **Error Pages**: 404, 500

---

## Design System Guidelines

### Color Palette Suggestions
- **Primary**: Creative/artistic (purple, teal, or vibrant)
- **Secondary**: Contrast color for CTAs
- **Success**: Green for minted/owned
- **Warning**: Yellow for low supply
- **Error**: Red for sold out/errors
- **Neutral**: Grays for text/backgrounds

### Typography
- **Headings**: Bold, modern sans-serif
- **Body**: Clean, readable (16px base)
- **Mono**: For prompt templates/code-like text

### Components
- **Buttons**: Clear primary/secondary hierarchy
- **Cards**: Consistent shadow + border radius
- **Inputs**: Clear focus states
- **Modals**: Backdrop blur + centered

### Responsive Breakpoints
- **Mobile**: 320px - 767px (1 column)
- **Tablet**: 768px - 1023px (2 columns)
- **Desktop**: 1024px+ (3 columns)

---

## Edge Cases & States

### Supply States
- **Plenty Available**: Green, encouraging
- **Low Supply**: Yellow, urgency
- **Sold Out**: Gray, show "Sold Out" badge
- **You Minted Last**: Special badge

### Image States
- **Generating**: Loading spinner
- **Success**: Show image
- **Failed**: Error message + retry
- **Processing**: Show placeholder + "Processing..."

### Auth States
- **Not Signed In**: Show CTAs to sign in for mint
- **Signed In**: Show username/avatar in header
- **My Content**: Highlight editions you own

---

## User Flows

### Flow 1: Player Discovers & Mints
1. Land on Home
2. Browse Scene cards
3. Click interesting Scene
4. View Scene Detail
5. Click "Play" to try it out
6. Like the result, click "Mint This"
7. Sign in (if needed)
8. Confirm mint
9. Success! View edition or collection

### Flow 2: Designer Creates Scene
1. Click "Create Scene"
2. Enter basic info (title, description, image)
3. Define template with slots
4. Provide vocabulary for each slot
5. Preview outputs
6. Adjust if needed
7. Publish
8. Share Scene link

### Flow 3: Player Explores Collection
1. Sign in
2. Navigate to "My Collection"
3. See all owned editions
4. Click edition to view detail
5. Share or view scene

---

## Accessibility Notes
- Use semantic HTML (headings, buttons, etc.)
- Ensure keyboard navigation works
- Add ARIA labels where needed
- Sufficient color contrast (WCAG AA minimum)
- Alt text for all images
- Focus indicators visible

---

## Future Enhancements (Out of MVP Scope)
- Edition transfers/gifting
- Pricing/payments for mints
- Secondary marketplace
- Designer analytics dashboard
- Social features (likes, comments, follows)
- Edition history/provenance
- Download high-res images
- Custom color schemes per Scene
- Collaborative Scenes

---

## Questions for Designer

1. **Visual Style**: Playful/gamified vs. gallery/artistic?
2. **Animation Level**: Subtle vs. dynamic?
3. **Mobile Priority**: Mobile-first design?
4. **Brand Colors**: Any preferences or existing brand?
5. **Inspiration**: Any reference sites/apps you like?

---

This spec should give your designer everything they need to create a beautiful, functional UI. Let me know if you want me to create wireframes, mockups, or any specific component in more detail!
