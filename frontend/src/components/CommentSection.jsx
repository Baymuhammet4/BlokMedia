import React, { useState } from 'react';
import { useContentStore } from '../stores/contentStore';

export default function CommentSection({ mediaId, type }) {
  const { comments, createComment } = useContentStore();
  const [commentText, setCommentText] = useState('');
  const [isLoading, setIsLoading] = useState(false);

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (!commentText.trim()) return;

    setIsLoading(true);
    try {
      await createComment({
        content: commentText,
        video_id: type === 'video' ? mediaId : null,
        photo_id: type === 'photo' ? mediaId : null,
      });
      setCommentText('');
    } catch (error) {
      console.error('Comment error:', error);
    } finally {
      setIsLoading(false);
    }
  };

  const mediaComments = comments.filter(c =>
    type === 'video' ? c.video_id === mediaId : c.photo_id === mediaId
  );

  return (
    <div className="mt-6 pt-4 border-t">
      <h4 className="font-semibold text-gray-900 mb-4">Yorumlar</h4>

      {/* Comment Form */}
      <form onSubmit={handleSubmit} className="mb-4">
        <div className="flex gap-2">
          <input
            type="text"
            value={commentText}
            onChange={(e) => setCommentText(e.target.value)}
            placeholder="Yorum ekle..."
            className="flex-1 px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 text-sm"
          />
          <button
            type="submit"
            disabled={isLoading || !commentText.trim()}
            className="px-4 py-2 bg-blue-500 text-white rounded-lg font-semibold hover:bg-blue-600 transition disabled:opacity-50 text-sm"
          >
            Gönder
          </button>
        </div>
      </form>

      {/* Comments List */}
      <div className="space-y-3 max-h-64 overflow-y-auto">
        {mediaComments.length === 0 ? (
          <p className="text-gray-500 text-sm">Henüz yorum yok</p>
        ) : (
          mediaComments.map((comment) => (
            <div
              key={comment.comment_id}
              className="p-3 bg-gray-50 rounded-lg border border-gray-200"
            >
              <div className="flex justify-between items-start mb-1">
                <span className="font-medium text-sm text-gray-900">
                  {comment.username || 'Anonim'}
                </span>
                <span className="text-xs text-gray-500">
                  {new Date(comment.created_at).toLocaleDateString('tr-TR')}
                </span>
              </div>
              <p className="text-sm text-gray-700">{comment.content}</p>
            </div>
          ))
        )}
      </div>
    </div>
  );
}
