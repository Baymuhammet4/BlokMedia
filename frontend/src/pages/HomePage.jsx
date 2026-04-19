import React, { useEffect, useState } from 'react';
import { useContentStore } from '../stores/contentStore';
import { useAuthStore } from '../stores/authStore';
import MediaCard from '../components/MediaCard';
import UploadModal from '../components/UploadModal';

export default function HomePage() {
  const { allMedia, allMediaLoading, fetchAllMedia } = useContentStore();
  const { user } = useAuthStore();
  const [showUpload, setShowUpload] = useState(false);
  const [uploadType, setUploadType] = useState('video');

  useEffect(() => {
    if (user) {
      fetchAllMedia();
    }
  }, [user, fetchAllMedia]);

  const handleUploadClick = (type) => {
    setUploadType(type);
    setShowUpload(true);
  };

  return (
    <div className="min-h-screen bg-gray-50">
      <div className="max-w-4xl mx-auto py-8 px-4">
        {/* Upload Section */}
        <div className="grid grid-cols-2 gap-4 mb-8">
          <button
            onClick={() => handleUploadClick('video')}
            className="bg-blue-500 hover:bg-blue-600 text-white py-3 rounded-lg font-semibold transition"
          >
            📹 Video Yükle
          </button>
          <button
            onClick={() => handleUploadClick('photo')}
            className="bg-purple-500 hover:bg-purple-600 text-white py-3 rounded-lg font-semibold transition"
          >
            📸 Fotoğraf Yükle
          </button>
        </div>

        {/* Media Feed */}
        <div className="space-y-6">
          {allMediaLoading ? (
            <div className="text-center py-12">
              <div className="spinner"></div>
              <p className="text-gray-500 mt-4">İçerik yükleniyor...</p>
            </div>
          ) : allMedia.length === 0 ? (
            <div className="text-center py-12 bg-white rounded-lg">
              <p className="text-gray-500">Henüz içerik yok. Bir şeyler yükleyin!</p>
            </div>
          ) : (
            allMedia.map((item) => (
              <MediaCard
                key={item.video_id || item.photo_id}
                item={item}
                type={item.video_url ? 'video' : 'photo'}
              />
            ))
          )}
        </div>
      </div>

      {showUpload && (
        <UploadModal
          type={uploadType}
          onClose={() => setShowUpload(false)}
          onSuccess={() => {
            setShowUpload(false);
            fetchAllMedia();
          }}
        />
      )}
    </div>
  );
}
