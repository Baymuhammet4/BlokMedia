import React, { useState } from 'react';
import { useContentStore } from '../stores/contentStore';

export default function UploadModal({ type, onClose, onSuccess }) {
  const { createVideo, createPhoto } = useContentStore();
  const [formData, setFormData] = useState({
    title: '',
    description: '',
    file: null,
  });
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState('');

  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData(prev => ({ ...prev, [name]: value }));
  };

  const handleFileChange = (e) => {
    const file = e.target.files[0];
    if (file) {
      if (type === 'video' && !file.type.startsWith('video/')) {
        setError('Please select a valid video file');
        return;
      }
      if (type === 'photo' && !file.type.startsWith('image/')) {
        setError('Please select a valid image file');
        return;
      }
      setFormData(prev => ({ ...prev, file }));
      setError('');
    }
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');

    if (!formData.title.trim()) {
      setError('Başlık gerekli');
      return;
    }
    if (!formData.file) {
      setError(`${type === 'video' ? 'Video' : 'Fotoğraf'} gerekli`);
      return;
    }

    setIsLoading(true);
    try {
      const data = {
        title: formData.title,
        description: formData.description,
        [type === 'video' ? 'video' : 'photo']: formData.file,
      };

      if (type === 'video') {
        await createVideo(data);
      } else {
        await createPhoto(data);
      }

      onSuccess();
    } catch (err) {
      setError(err.response?.data?.message || `${type} yükleme başarısız`);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
      <div className="bg-white rounded-lg shadow-xl p-8 w-full max-w-md">
        <h2 className="text-2xl font-bold mb-6">
          {type === 'video' ? 'Video' : 'Fotoğraf'} Yükle
        </h2>

        {error && (
          <div className="mb-4 p-4 bg-red-100 text-red-700 rounded-lg text-sm">
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Başlık</label>
            <input
              type="text"
              name="title"
              value={formData.title}
              onChange={handleChange}
              placeholder="Başlık girin"
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Tanım</label>
            <textarea
              name="description"
              value={formData.description}
              onChange={handleChange}
              placeholder="Tanım girin"
              rows="4"
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">
              {type === 'video' ? 'Video Seç' : 'Fotoğraf Seç'}
            </label>
            <div className="border-2 border-dashed border-gray-300 rounded-lg p-6 text-center cursor-pointer hover:border-blue-500 transition">
              <input
                type="file"
                onChange={handleFileChange}
                accept={type === 'video' ? 'video/*' : 'image/*'}
                className="hidden"
                id="file-input"
              />
              <label htmlFor="file-input" className="cursor-pointer">
                <p className="text-gray-600">
                  {formData.file ? formData.file.name : `${type === 'video' ? 'Video' : 'Fotoğraf'} seçmek için tıkla`}
                </p>
              </label>
            </div>
          </div>

          <div className="flex gap-4 pt-4">
            <button
              type="submit"
              disabled={isLoading}
              className="flex-1 bg-blue-500 hover:bg-blue-600 text-white py-2 rounded-lg font-semibold transition disabled:opacity-50"
            >
              {isLoading ? 'Yükleniyor...' : 'Yükle'}
            </button>
            <button
              type="button"
              onClick={onClose}
              className="flex-1 bg-gray-500 hover:bg-gray-600 text-white py-2 rounded-lg font-semibold transition"
            >
              İptal
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
