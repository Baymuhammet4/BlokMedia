# Blok Frontend - Complete Documentation

## Table of Contents
1. [Overview](#overview)
2. [Setup Guide](#setup-guide)
3. [Architecture](#architecture)
4. [Component Guide](#component-guide)
5. [State Management](#state-management)
6. [API Integration](#api-integration)
7. [Styling](#styling)
8. [Deployment](#deployment)

---

## Overview

Blok Frontend is a modern React 18 application built with Vite, Tailwind CSS, and Zustand for state management. It provides a complete social media experience with video/photo sharing, comments, and likes.

### Tech Stack Breakdown

| Technology | Purpose | Version |
|-----------|---------|---------|
| React | UI Framework | 18.2.0+ |
| React Router | Client Routing | 6.20.0+ |
| Zustand | State Management | 4.4.0+ |
| Axios | HTTP Client | 1.6.0+ |
| Tailwind CSS | Styling | 3.4.0+ |
| Vite | Build Tool | 5.0.0+ |

---

## Setup Guide

### 1. Prerequisites
```bash
# Verify Node.js and npm
node --version  # Should be 16+
npm --version   # Should be 8+
```

### 2. Installation
```bash
cd frontend
npm install
```

### 3. Environment Configuration
```bash
# Copy example env file
cp .env.example .env

# Edit .env with your settings
nano .env
```

### 4. Development Server
```bash
npm run dev
```

The app will be available at `http://localhost:3000`

### 5. Production Build
```bash
npm run build
npm run preview
```

---

## Architecture

### Directory Structure

```
frontend/
├── src/
│   ├── api/
│   │   └── client.js          # Axios client and API endpoints
│   ├── components/
│   │   ├── Navbar.jsx
│   │   ├── MediaCard.jsx
│   │   ├── CommentSection.jsx
│   │   ├── UploadModal.jsx
│   │   └── ProtectedRoute.jsx
│   ├── pages/
│   │   ├── HomePage.jsx
│   │   ├── LoginPage.jsx
│   │   ├── RegisterPage.jsx
│   │   └── ProfilePage.jsx
│   ├── stores/
│   │   ├── authStore.js       # Authentication state
│   │   └── contentStore.js    # Content state (videos, photos, etc)
│   ├── hooks/
│   │   └── useAsync.js
│   ├── utils/
│   │   └── helpers.js
│   ├── App.jsx
│   ├── main.jsx
│   └── index.css
├── public/
├── vite.config.js
├── tailwind.config.js
├── postcss.config.js
├── package.json
├── .env.example
├── .eslintrc.json
└── README.md
```

### Data Flow

```
User Action
    ↓
Component
    ↓
Zustand Store (State Update)
    ↓
API Client (HTTP Request)
    ↓
Backend API
    ↓
Response
    ↓
Store Update (Zustand)
    ↓
Component Re-render
```

---

## Component Guide

### Navbar Component
**Location**: `src/components/Navbar.jsx`

Displays navigation with:
- App logo and branding
- User authentication status
- Navigation links
- User profile info
- Logout button

**Usage**:
```jsx
import Navbar from './components/Navbar';

// Used in App.jsx - renders on every page
```

### MediaCard Component
**Location**: `src/components/MediaCard.jsx`

Displays video/photo with:
- Media preview (video player or image)
- Title and description
- Like button
- Comment section
- Metadata (date, creator)

**Props**:
```jsx
<MediaCard
  item={mediaObject}
  type={'video' | 'photo'}
/>
```

### CommentSection Component
**Location**: `src/components/CommentSection.jsx`

Features:
- Display existing comments
- Comment input form
- Real-time comment updates

**Props**:
```jsx
<CommentSection
  mediaId={videoId}
  type={'video' | 'photo'}
/>
```

### UploadModal Component
**Location**: `src/components/UploadModal.jsx`

Modal dialog for uploading content:
- Title and description input
- File selection
- Validation
- Error handling

**Props**:
```jsx
<UploadModal
  type={'video' | 'photo'}
  onClose={() => {}}
  onSuccess={() => {}}
/>
```

### ProtectedRoute Component
**Location**: `src/components/ProtectedRoute.jsx`

Wrapper for protected pages:
- Checks authentication
- Redirects to login if not authenticated
- Fetches user profile on first load

**Usage**:
```jsx
<Route
  path="/profile"
  element={
    <ProtectedRoute>
      <ProfilePage />
    </ProtectedRoute>
  }
/>
```

---

## State Management

### Zustand Store Architecture

#### Auth Store (`src/stores/authStore.js`)

**State**:
```javascript
{
  user: User | null,
  token: string | null,
  isLoading: boolean,
  error: string | null
}
```

**Actions**:
```javascript
// Authentication
login(username: string, password: string)
register(username: string, email: string, password: string)
logout()

// Profile
fetchProfile()
updateProfile(data: object)
deleteAccount()

// Utils
setError(error: string)
clearError()
```

#### Content Store (`src/stores/contentStore.js`)

**Features**:
- Video management (fetch, create, delete)
- Photo management (fetch, create, delete)
- Comments (fetch, create)
- Likes (create, delete)
- All media combined feed

**Usage Example**:
```javascript
import { useContentStore } from './stores/contentStore';

function Component() {
  const { 
    videos, 
    videosLoading, 
    fetchVideos 
  } = useContentStore();

  useEffect(() => {
    fetchVideos();
  }, []);

  return <div>{videos.map(v => ...)}</div>;
}
```

---

## API Integration

### Client Configuration

**File**: `src/api/client.js`

Features:
- Axios instance with base URL
- Automatic JWT token injection
- Error handling
- Organized endpoint groups

### API Endpoints

#### Authentication
```javascript
authAPI.register(data)
authAPI.login(data)
authAPI.getProfile()
authAPI.updateProfile(data)
authAPI.deleteAccount()
```

#### Videos
```javascript
videosAPI.list(page, limit)
videosAPI.getById(id)
videosAPI.create(data)
videosAPI.delete(id)
```

#### Photos
```javascript
photosAPI.list(page, limit)
photosAPI.getById(id)
photosAPI.create(data)
photosAPI.delete(id)
```

#### Comments
```javascript
commentsAPI.list(page, limit)
commentsAPI.create(data)
```

#### Likes
```javascript
likesAPI.create(data)
likesAPI.delete(data)
```

#### Media
```javascript
mediaAPI.listAll(page, limit)
```

### Making API Calls

**Pattern 1: Using Zustand Store (Recommended)**
```javascript
const { videos, fetchVideos } = useContentStore();
await fetchVideos();
```

**Pattern 2: Direct API Client**
```javascript
import { videosAPI } from '../api/client';
const videos = await videosAPI.list();
```

---

## Styling

### Tailwind CSS Configuration

**File**: `tailwind.config.js`

**Customizations**:
```javascript
{
  colors: {
    primary: '#3B82F6',
    secondary: '#8B5CF6',
  }
}
```

### Global Styles

**File**: `src/index.css`

Custom utilities:
```css
.btn-primary
.btn-secondary
.input-field
.card
.spinner
```

### Responsive Design

All components use Tailwind's responsive classes:
```jsx
<div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3">
  {/* Responsive grid */}
</div>
```

---

## Key Pages

### Login Page (`/login`)
- Username and password input
- Form validation
- Error messages
- Link to registration

### Register Page (`/register`)
- Username, email, password fields
- Password confirmation
- Input validation
- Link to login

### Home Page (`/`)
- Upload buttons for video/photo
- Social media feed
- Like and comment on content
- Protected route (requires authentication)

### Profile Page (`/profile`)
- Display user information
- Edit profile
- Delete account
- Protected route

---

## Development Tips

### Hot Module Replacement (HMR)
Vite automatically loads changes without full page refresh during development.

### React DevTools
Install React DevTools browser extension for debugging.

### Network Debugging
1. Open DevTools (F12)
2. Go to Network tab
3. Monitor API calls
4. Check response status and data

### State Debugging
```javascript
// In console - check store state
import { useAuthStore } from './stores/authStore';
useAuthStore.getState()
```

### Debugging API Calls
```javascript
// All API responses logged (dev mode)
// Check Network tab in DevTools
```

---

## Deployment

### Build Output

```bash
npm run build
# Creates dist/ folder with optimized files
```

### Hosting Options

#### Vercel (Recommended)
```bash
npm install -g vercel
vercel deploy
```

#### Netlify
```bash
npm install -g netlify-cli
netlify deploy --prod --dir=dist
```

#### GitHub Pages
Update `vite.config.js`:
```javascript
export default defineConfig({
  base: '/repo-name/',
  // ...
})
```

#### Traditional Server
1. Build: `npm run build`
2. Upload `dist/` folder to server
3. Configure server for SPA routing (all routes → index.html)

### Environment Variables for Production
```env
REACT_APP_API_URL=https://api.blok.com
REACT_APP_DEBUG=false
```

---

## Performance Optimization

### Code Splitting
React Router automatically code-splits pages.

### Lazy Loading
```javascript
import { lazy, Suspense } from 'react';

const HomePage = lazy(() => import('./pages/HomePage'));

<Suspense fallback={<Loading />}>
  <HomePage />
</Suspense>
```

### Image Optimization
Use modern formats:
```jsx
<img src="photo.webp" alt="description" />
```

---

## Common Issues & Solutions

| Issue | Solution |
|-------|----------|
| API 404 errors | Check backend is running on correct port |
| CORS errors | Verify backend CORS headers |
| Token not persisting | Check localStorage is enabled |
| Styling not applied | Rebuild Tailwind CSS with `npm install` |

---

## Contributing

1. Create a feature branch
2. Make changes
3. Test thoroughly
4. Submit pull request

---

## License

MIT - Free to use!
