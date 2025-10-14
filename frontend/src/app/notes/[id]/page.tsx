'use client';

import { useState, useEffect } from 'react';
import { useRouter, useParams } from 'next/navigation';
import { notesAPI, Note } from '@/lib/api';
import { getUser, isAuthenticated, removeToken } from '@/lib/auth';
import { ArrowLeft, Trash2, Calendar, User } from 'lucide-react';

export default function NoteDetail() {
  const [note, setNote] = useState<Note | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const router = useRouter();
  const params = useParams();
  const user = getUser();

  useEffect(() => {
    // Check authentication before fetching note
    if (!isAuthenticated()) {
      router.push('/login');
      return;
    }
    fetchNote();
  }, []);

  const fetchNote = async () => {
    try {
      const id = parseInt(params.id as string);
      const data = await notesAPI.getById(id);
      setNote(data);
    } catch (error: any) {
      // If unauthorized, redirect to login
      if (error.response?.status === 401) {
        removeToken();
        router.push('/login');
      } else {
        setError(error.response?.data?.error || 'Error fetching note');
      }
    } finally {
      setLoading(false);
    }
  };

  const handleDelete = async () => {
    if (!note || !confirm('Are you sure you want to delete this note?')) return;
    
    try {
      await notesAPI.delete(note.id);
      router.push('/');
    } catch (error: any) {
      alert(error.response?.data?.error || 'Error deleting note');
    }
  };

  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-blue-50 to-indigo-100">
        <div className="text-xl">Loading...</div>
      </div>
    );
  }

  if (error || !note) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-blue-50 to-indigo-100">
        <div className="text-center">
          <p className="text-xl text-red-600 mb-4">{error || 'Note not found'}</p>
          <button
            onClick={() => router.push('/')}
            className="text-indigo-600 hover:text-indigo-700"
          >
            Go back to notes
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100">
      <nav className="bg-white shadow-sm border-b">
        <div className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between items-center h-16">
            <button
              onClick={() => router.push('/')}
              className="flex items-center gap-2 text-gray-600 hover:text-gray-800"
            >
              <ArrowLeft size={20} />
              Back to Notes
            </button>
            {user && user.id === note.user_id && (
              <button
                onClick={handleDelete}
                className="flex items-center gap-2 bg-red-600 text-white px-4 py-2 rounded-lg hover:bg-red-700 transition"
              >
                <Trash2 size={18} />
                Delete Note
              </button>
            )}
          </div>
        </div>
      </nav>

      <main className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <article className="bg-white rounded-xl shadow-lg overflow-hidden">
          {note.image_url && (
            <img 
              src={note.image_url} 
              alt={note.title}
              className="w-full h-96 object-cover"
            />
          )}
          
          <div className="p-8">
            <h1 className="text-4xl font-bold text-gray-800 mb-4">{note.title}</h1>
            
            <div className="flex items-center gap-6 text-sm text-gray-600 mb-6 pb-6 border-b">
              <div className="flex items-center gap-2">
                <User size={18} />
                <span>By: <strong>{note.username}</strong></span>
              </div>
              <div className="flex items-center gap-2">
                <Calendar size={18} />
                <span>{new Date(note.created_at).toLocaleDateString('en-US', {
                  year: 'numeric',
                  month: 'long',
                  day: 'numeric'
                })}</span>
              </div>
            </div>

            <div className="prose prose-lg max-w-none">
              <p className="text-gray-700 whitespace-pre-wrap leading-relaxed">
                {note.content}
              </p>
            </div>
          </div>
        </article>
      </main>
    </div>
  );
}
