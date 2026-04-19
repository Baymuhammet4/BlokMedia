import React, { useState, useEffect } from 'react';
import { useContentStore } from '../stores/contentStore';
import { useAuthStore } from '../stores/authStore';
import CommentSection from './CommentSection';

export default function MediaCard({ item, type }) {
  const { createLike, deleteLike, likes } = useContentStore();
  const { user } = useAuthStore();
  const [isLiked, setIsLiked] = useState(false);
  const [likeCount, setLikeCount] = useState(0);
  const [showComments, setShowComments] = useState(false);

  useEffect(() => {
    const userLiked = likes.some(
      (like) =>
        (like.video_id === item.video_id && type === 'video') ||
        (like.photo_id === item.photo_id && type === 'photo')
    );
    setIsLiked(userLiked);
  }, [likes, item, type]);

  const handleLike = async () => {
    try {
      if (isLiked) {
        await deleteLike({
          video_id: type === 'video' ? item.video_id : null,
          photo_id: type === 'photo' ? item.photo_id : null,
        });
      } else {
        await createLike({
          video_id: type === 'video' ? item.video_id : null,
          photo_id: type === 'photo' ? item.photo_id : null,
        });
      }
      setIsLiked(!isLiked);
    } catch (error) {
      console.error('Like error:', error);
    }
  };

  return (
    <div className="bg-white rounded-lg shadow-md overflow-hidden hover:shadow-lg transition">
      {/* Media */}
      <div className="bg-gray-100 aspect-video flex items-center justify-center overflow-hidden">
        {type === 'video' ? (
          <video
            src={item.video_url}
            controls
            className="w-full h-full object-cover"
          />
        ) : (
          <img
            src={item.photo_url}
            alt={item.title}
            className="w-full h-full object-cover"
          />
        )}
      </div>

      {/* Content */}
      <div className="p-4">
        <h3 className="text-lg font-semibold text-gray-900 mb-2">{item.title}</h3>
        <p className="text-gray-600 text-sm mb-4">{item.description}</p>

        {/* Info */}
        <div className="flex items-center justify-between text-sm text-gray-500 mb-4">
          <span>{new Date(item.created_at).toLocaleDateString('tr-TR')}</span>
          <span className="text-gray-700 font-medium">Tarafından: {item.username || 'Anonim'}</span>
        </div>

        {/* Actions */}
        <div className="flex gap-4 border-t pt-4">
          <button
            onClick={handleLike}
            className={`flex-1 py-2 rounded-lg font-semibold transition ${
              isLiked
                ? 'bg-red-100 text-red-600 hover:bg-red-200'
                : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
            }`}
          >
            ❤️ Beğen
          </button>
          <button
            onClick={() => setShowComments(!showComments)}
            className="flex-1 py-2 rounded-lg font-semibold bg-gray-100 text-gray-600 hover:bg-gray-200 transition"
          >
            💬 Yorum
          </button>
        </div>

        {/* Comments Section */}
        {showComments && <CommentSection mediaId={item.video_id || item.photo_id} type={type} />}
      </div>
    </div>
  );
}
