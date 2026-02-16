# Web UI Visual Guide

## Interface Overview

### 1. Welcome Screen
When you first open the application, you'll see:

```
┌─────────────────────────────────────────────────────────────┐
│  🔷 API Discovery Assistant                      [3 Services]│
│     Find the right APIs across your microservices            │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  👋 Welcome to API Discovery                                 │
│                                                               │
│  I can help you find APIs across these services:             │
│                                                               │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │ Employee     │  │ Department   │  │ Payroll      │      │
│  │ Service      │  │ Service      │  │ Service      │      │
│  │              │  │              │  │              │      │
│  │ Managing     │  │ Org structure│  │ Salary &     │      │
│  │ employee info│  │ & statistics │  │ compensation │      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
│                                                               │
│  Try these examples:                                         │
│  ┌───────────────────────────────────────────┐              │
│  │ Where can I get employee info?            │              │
│  └───────────────────────────────────────────┘              │
│  ┌───────────────────────────────────────────┐              │
│  │ How do I get department statistics?       │              │
│  └───────────────────────────────────────────┘              │
│                                                               │
├─────────────────────────────────────────────────────────────┤
│  💬 Ask me about APIs...                         [Send 📤]  │
└─────────────────────────────────────────────────────────────┘
```

**Key Elements:**
- **Header**: Shows app name and number of loaded services
- **Service Cards**: Display each microservice with description
- **Example Queries**: Clickable buttons for quick start
- **Input Area**: Text box with send button

### 2. Chat Conversation

After sending a message:

```
┌─────────────────────────────────────────────────────────────┐
│  🔷 API Discovery Assistant                      [3 Services]│
│     Find the right APIs across your microservices            │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  🤖 API Assistant                                   10:30 AM │
│  ┌─────────────────────────────────────────────────────────┐│
│  │ You can retrieve employee information from the          ││
│  │ Employee Service:                                       ││
│  │                                                         ││
│  │ **Primary Endpoint:**                                   ││
│  │ GET http://localhost:8001/api/v1/employees/{id}        ││
│  │                                                         ││
│  │ **Example:**                                            ││
│  │ ```                                                     ││
│  │ curl -X GET "http://localhost:8001/api/v1/..."         ││
│  │ ```                                                     ││
│  └─────────────────────────────────────────────────────────┘│
│                                                               │
│                                                  👤 You 10:30│
│                          ┌─────────────────────────────────┐│
│                          │ Where can I get employee info? ││
│                          └─────────────────────────────────┘│
│                                                               │
├─────────────────────────────────────────────────────────────┤
│  💬 Ask me about APIs...                         [Send 📤]  │
└─────────────────────────────────────────────────────────────┘
```

**Message Styles:**
- **Assistant Messages**: Left-aligned, light gray background, 🤖 avatar
- **User Messages**: Right-aligned, purple gradient background, 👤 avatar
- **Timestamps**: Show when each message was sent
- **Markdown Rendering**: Code blocks, headers, lists all formatted

### 3. Typing Indicator

While waiting for response:

```
  🤖 API Assistant
  ┌─────────────────────────────────────────────────────────┐
  │ ● ● ●  (animated dots)                                  │
  └─────────────────────────────────────────────────────────┘
```

### 4. Color Scheme

**Primary Colors:**
- Purple Gradient: `#667eea → #764ba2`
- Background: White (`#ffffff`)
- Text: Dark Gray (`#1a202c`, `#4a5568`)
- Borders: Light Gray (`#e2e8f0`)

**Interactive Elements:**
- Hover: Slight lift with shadow
- Active: Deeper gradient
- Disabled: 50% opacity

### 5. Responsive Design

**Desktop (> 768px):**
```
┌────────────────────────────────────────────────────────┐
│              Full Width Layout                          │
│  Services in 3-column grid                             │
│  Examples in 2-column grid                             │
│  Messages: 70% max width                               │
└────────────────────────────────────────────────────────┘
```

**Tablet (768px - 480px):**
```
┌─────────────────────────────────┐
│     Adjusted Layout              │
│  Services in 2-column grid      │
│  Examples in 1-column           │
│  Messages: 85% max width        │
└─────────────────────────────────┘
```

**Mobile (< 480px):**
```
┌─────────────────┐
│  Mobile Layout  │
│  Single column  │
│  Stack header   │
│  Full-width msgs│
└─────────────────┘
```

## UI Components Breakdown

### Header Component
```
Properties:
- Fixed height: Auto
- Background: White
- Border radius: 16px
- Shadow: Subtle drop shadow
- Padding: 24px 32px
```

### Service Card
```
Features:
- Gradient background (light)
- Border: 2px solid purple (30% opacity)
- Hover effect: Lift 2px, add shadow
- Click: Navigate or show details
```

### Message Bubble
```
User Message:
- Align: Right
- Background: Purple gradient
- Text color: White
- Border radius: 12px

Assistant Message:
- Align: Left
- Background: Light gray
- Text color: Dark gray
- Border radius: 12px
```

### Input Box
```
Features:
- Multi-line textarea
- Auto-resize (max 120px)
- Border changes on focus (purple)
- Send button with gradient
- Keyboard shortcuts
```

## Keyboard Shortcuts

- **Enter**: Send message
- **Shift + Enter**: New line
- **Esc**: Clear input (future feature)

## Animation Details

1. **Message Fade In**: 0.3s ease animation
2. **Hover Effects**: 0.2s transition
3. **Typing Dots**: 1.4s infinite loop
4. **Button Press**: Transform + shadow

## Accessibility Features

- Semantic HTML tags
- ARIA labels (can be added)
- Keyboard navigation
- Color contrast ratios meet WCAG AA
- Responsive font sizes

## Loading States

1. **Initial Load**: Services badge shows "Loading..."
2. **Sending Message**: Send button disabled
3. **Waiting for Response**: Typing indicator
4. **Error State**: Red error message bubble

## Example Message Formats

### Code Block
```bash
curl -X GET "http://localhost:8001/api/v1/employees/emp-001"
```

### Headers
**Primary Endpoint**
GET /api/v1/employees/{id}

### Lists
- First item
- Second item
- Third item

### Bold Text
**Important information** stands out

### Links
Contact: email@example.com

## Best Practices

1. **Ask Clear Questions**: "Where can I get employee data?"
2. **Be Specific**: "Show me payroll APIs with salary information"
3. **Follow Up**: "Can I filter those employees by department?"
4. **Use Examples**: Click example queries to learn format

## Tips for Best Experience

- 💡 Use the example queries to get started
- 💡 Scroll through service cards to understand what's available
- 💡 Copy curl commands directly from responses
- 💡 Ask follow-up questions for more details
- 💡 Use Shift+Enter for multi-line queries

## Common UI Patterns

**Pattern 1: Service Discovery**
```
You: "Which service has X?"
Bot: "Service Y has X. Here's the endpoint..."
```

**Pattern 2: API Details**
```
You: "How do I use endpoint X?"
Bot: "Here's the complete info:
      - Method: GET
      - Parameters: ...
      - Example: ..."
```

**Pattern 3: Cross-Service**
```
You: "Get employee and payroll together?"
Bot: "You'll need to call:
      1. Employee Service for...
      2. Payroll Service for..."
```
