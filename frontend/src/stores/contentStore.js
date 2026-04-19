import { create } from 'zustand';
import { videosAPI, photosAPI, commentsAPI, likesAPI, mediaAPI } from '../api/client';

export const useContentStore = create((set, get) => ({
  // Videos
  videos: [],
  videosLoading: false,
  
  fetchVideos: async (page = 1) => {
    set({ videosLoading: true });
    try {
      const response = await videosAPI.list(page);
      set({ videos: response.data, videosLoading: false });
      return response.data;
    } catch (error) {
      set({ videosLoading: false });
      throw error;
    }
  },

  createVideo: async (data) => {
    try {
      const response = await videosAPI.create(data);
      set({ videos: [response.data, ...get().videos] });
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  deleteVideo: async (id) => {
    try {
      await videosAPI.delete(id);
      set({ videos: get().videos.filter(v => v.video_id !== id) });
    } catch (error) {
      throw error;
    }
  },

  // Photos
  photos: [],
  photosLoading: false,

  fetchPhotos: async (page = 1) => {
    set({ photosLoading: true });
    try {
      const response = await photosAPI.list(page);
      set({ photos: response.data, photosLoading: false });
      return response.data;
    } catch (error) {
      set({ photosLoading: false });
      throw error;
    }
  },

  createPhoto: async (data) => {
    try {
      const response = await photosAPI.create(data);
      set({ photos: [response.data, ...get().photos] });
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  deletePhoto: async (id) => {
    try {
      await photosAPI.delete(id);
      set({ photos: get().photos.filter(p => p.photo_id !== id) });
    } catch (error) {
      throw error;
    }
  },

  // Comments
  comments: [],
  commentsLoading: false,

  fetchComments: async (page = 1) => {
    set({ commentsLoading: true });
    try {
      const response = await commentsAPI.list(page);
      set({ comments: response.data, commentsLoading: false });
      return response.data;
    } catch (error) {
      set({ commentsLoading: false });
      throw error;
    }
  },

  createComment: async (data) => {
    try {
      const response = await commentsAPI.create(data);
      set({ comments: [response.data, ...get().comments] });
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Likes
  likes: [],

  createLike: async (data) => {
    try {
      const response = await likesAPI.create(data);
      set({ likes: [...get().likes, response.data] });
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  deleteLike: async (data) => {
    try {
      await likesAPI.delete(data);
      const { video_id, photo_id } = data;
      set({
        likes: get().likes.filter(
          l => !(l.video_id === video_id || l.photo_id === photo_id)
        )
      });
    } catch (error) {
      throw error;
    }
  },

  // AllMedia
  allMedia: [],
  allMediaLoading: false,

  fetchAllMedia: async (page = 1) => {
    set({ allMediaLoading: true });
    try {
      const response = await mediaAPI.listAll(page);
      set({ allMedia: response.data, allMediaLoading: false });
      return response.data;
    } catch (error) {
      set({ allMediaLoading: false });
      throw error;
    }
  },
}));
