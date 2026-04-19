# Blok Frontend

Modern React-based frontend for Blok social media platform.

## 🚀 Features

- ✅ User Authentication (Login/Register)
- ✅ Video & Photo Upload
- ✅ Social Feed (All Media)
- ✅ Like/Unlike Content
- ✅ Comment System
- ✅ User Profile Management
- ✅ Responsive Design (Tailwind CSS)
- ✅ State Management (Zustand)
- ✅ Modern React 18

## 📋 Prerequisites

- Node.js 16+
- npm or yarn
- Blok backend API running on `http://localhost:8080`

## 🔧 Installation

Clone the frontend repository:

```bash
cd frontend
npm install
```

Create `.env` file (copy from `.env.example`):

```bash
cp .env.example .env
```

Update the API URL if needed:

```env
REACT_APP_API_URL=http://localhost:8080
```

## 🏃 Development Server

Start the development server:

```bash
npm run dev
```

The app will open on `http://localhost:3000`

## 📦 Build

Create a production build:

```bash
npm run build
```

Preview the build:

```bash
npm run preview
```

## 📁 Project Structure

```
src/
├── api/           # API client and endpoints
├── components/    # Reusable components
│   ├── Navbar.jsx
│   ├── MediaCard.jsx
│   ├── CommentSection.jsx
│   ├── UploadModal.jsx
│   └── ProtectedRoute.jsx
├── pages/         # Page components
│   ├── HomePage.jsx
│   ├── LoginPage.jsx
│   ├── RegisterPage.jsx
│   └── ProfilePage.jsx
├── stores/        # Zustand state management
│   ├── authStore.js
│   └── contentStore.js
├── hooks/         # Custom React hooks
├── utils/         # Helper functions
├── App.jsx        # Main app component
├── main.jsx       # Entry point
└── index.css      # Tailwind styles
```

## 🎨 Pages

### Authentication
- **Login** (`/login`) - User login page
- **Register** (`/register`) - New user registration

### Main App
- **Home** (`/`) - Social feed with all media
- **Profile** (`/profile`) - User profile management

## 🔐 Authentication

The app uses JWT token-based authentication:

- Tokens are stored in `localStorage`
- Automatically added to API request headers
- Protected routes redirect to login if not authenticated

## 📝 API Integration

All API calls go through Zustand stores:

```javascript
// Auth Store
useAuthStore.login(username, password)
useAuthStore.logout()
useAuthStore.fetchProfile()

// Content Store
useContentStore.fetchVideos()
useContentStore.createVideo(data)
useContentStore.fetchPhotos()
useContentStore.createPhoto(data)
useContentStore.createComment(data)
useContentStore.createLike(data)
```

## 🎯 Key Components

### Navbar
Navigation bar with user info and logout button.

### Protected Routes
Wrapper component that redirects to login if not authenticated.

### MediaCard
Display video/photo with like and comment functionality.

### UploadModal
Modal for uploading videos or photos.

### CommentSection
Display and add comments to media.

## 🛠️ Tech Stack

- **React 18** - UI library
- **React Router v6** - Client-side routing
- **Zustand** - Lightweight state management
- **Axios** - HTTP client
- **Tailwind CSS** - Utility-first CSS
- **Vite** - Fast build tool

## 🚀 Deployment

### Build for production:
```bash
npm run build
```

### Deploy to hosting services:
- Vercel: `vercel deploy`
- Netlify: `netlify deploy`
- GitHub Pages: Configure in vite.config.js

## 📱 Browser Support

- Chrome (latest)
- Firefox (latest)
- Safari (latest)
- Edge (latest)

## 🐛 Troubleshooting

### API Connection Issues
- Ensure backend is running on `http://localhost:8080`
- Check `REACT_APP_API_URL` in `.env`

### Build Issues
- Delete `node_modules` and run `npm install` again
- Clear Vite cache: `rm -rf .vite`

### Login Issues
- Ensure credentials are correct
- Check browser console for error messages
- Verify backend API endpoints are accessible

## 📚 Resources

- [React Documentation](https://react.dev)
- [Tailwind CSS](https://tailwindcss.com)
- [Zustand](https://github.com/pmndrs/zustand)
- [React Router](https://reactrouter.com)
- [Axios](https://axios-http.com)

## 📄 License

MIT License - feel free to use this project!
