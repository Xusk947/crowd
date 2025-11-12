# APIs Page Structure

## Overview
This directory contains the API marketplace listing page with semantic search functionality.

## Directory Structure

```
apis/
├── _actions/
│   └── get-apis.ts          # Server action for fetching APIs
├── _components/
│   ├── api-card.tsx         # Individual API card component
│   ├── api-list-content.tsx # Main list component with search
│   ├── empty-state.tsx      # Empty states (no APIs / no results)
│   ├── loading-indicator.tsx # Loading spinner component
│   └── search-bar.tsx       # Search input component
├── _hooks/
│   ├── use-api-list.ts      # Hook for API list state management
│   ├── use-debounce.ts      # Debounce hook for search input
│   └── use-intersection-observer.ts # Infinite scroll hook
└── page.tsx                 # Page entry point

```

## Components

### `api-list-content.tsx`
Main component that orchestrates the API listing with search.

**Features:**
- Search bar always visible
- Semantic search with 500ms debounce
- Infinite scroll pagination
- Loading states
- Empty states

**State Flow:**
1. User types in search → `searchQuery` updates
2. After 500ms → `debouncedQuery` updates
3. `resetAndSearch()` called → fetches new results
4. Results displayed in grid

### `api-card.tsx`
Displays individual API information in a card format.

**Props:**
- `api: API` - API data object
- `locale: string` - Current locale for routing

**Features:**
- Hover effects
- Documentation link
- Tags display (max 3 + counter)
- Responsive design

### `search-bar.tsx`
Search input component with icon.

**Props:**
- `value: string` - Current search value
- `onChange: (value: string) => void` - Change handler

### `empty-state.tsx`
Displays empty states.

**Props:**
- `type: 'no-apis' | 'no-results'` - Type of empty state

### `loading-indicator.tsx`
Loading spinner with contextual messages.

**Props:**
- `hasMore: boolean` - Whether more data available
- `apisCount: number` - Current number of APIs
- `searchQuery: string` - Current search query

## Hooks

### `use-api-list.ts`
Manages API list state and data fetching.

**Returns:**
- `apis: API[]` - List of APIs
- `loading: boolean` - Loading state
- `hasMore: boolean` - More data available
- `loadApis: (query, isNewSearch) => void` - Load more APIs
- `resetAndSearch: (query) => void` - Reset and search

**Features:**
- Prevents duplicate requests
- Handles pagination
- Manages loading state

### `use-debounce.ts`
Generic debounce hook.

**Parameters:**
- `value: T` - Value to debounce
- `delay: number` - Delay in milliseconds

**Returns:**
- `T` - Debounced value

### `use-intersection-observer.ts`
Infinite scroll implementation.

**Parameters:**
- `onIntersect: () => void` - Callback when element intersects
- `enabled: boolean` - Whether observer is active

**Returns:**
- `RefObject<HTMLDivElement>` - Ref for target element

## Data Flow

```
User Input → SearchBar
    ↓
searchQuery (state)
    ↓
useDebounce (500ms)
    ↓
debouncedQuery
    ↓
resetAndSearch()
    ↓
use-api-list → loadApis()
    ↓
Server Action → get-apis.ts
    ↓
API Layer → apis.ts
    ↓
Backend API (/core/apis?query=...)
    ↓
Results → Update State
    ↓
Render API Cards
```

## Debug Logging

All components and hooks include console.log statements for debugging:
- `[ApiListContent]` - Main component logs
- `[useApiList]` - Hook state changes
- `[useDebounce]` - Debounce timing
- `[Action getAPIs]` - Server action calls
- `[API getAPIs]` - API layer requests

## Search Behavior

1. **Initial Load**: Fetches first 12 APIs without query
2. **User Types**: Search query updates immediately
3. **Debounce**: After 500ms of no typing, search executes
4. **New Search**: Resets offset to 0, clears old results
5. **Infinite Scroll**: Loads more when scrolling to bottom
6. **Search Bar**: Always visible, even when no results

## Performance Optimizations

- `useCallback` for memoized functions
- `useRef` for preventing unnecessary re-renders
- Debounced search to reduce API calls
- Intersection Observer for efficient infinite scroll
- Modular components for code splitting
