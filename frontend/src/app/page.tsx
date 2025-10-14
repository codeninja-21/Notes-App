'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { notesAPI, Note } from '@/lib/api';
import { isAuthenticated, getUser, removeToken } from '@/lib/auth';
import { PlusCircle, LogOut, Trash2, Eye } from 'lucide-react';

export default function Home() {
  const [notes, setNotes] = useState<Note[]>([]);
  const [loading, setLoading] = useState(true);
  const router = useRouter();
  const user = getUser();

  const fetchNotes = async () => {
    try {
      const data = await notesAPI.getAll();
      setNotes(data || []);
    } catch (error: any) {
      console.error('Error fetching notes:', error);
      // If unauthorized, redirect to login
      if (error.response?.status === 401) {
        removeToken();
        router.push('/login');
      } else {
        // Even if there's an error, just show empty notes
        setNotes([]);
      }
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    // Check authentication before fetching notes
    if (!isAuthenticated()) {
      router.push('/login');
      return;
    }
    fetchNotes();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const handleLogout = () => {
    removeToken();
    router.push('/login');
  };

  const handleDelete = async (id: number) => {
    if (!confirm('Are you sure you want to delete this note?')) return;
    
    try {
      await notesAPI.delete(id);
      setNotes(notes.filter(note => note.id !== id));
    } catch (error: any) {
      alert(error.response?.data?.error || 'Error deleting note');
    }
  };

  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="text-xl">Loading...</div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100">
      <nav className="bg-white shadow-sm border-b">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between items-center h-16">
            <h1 className="text-2xl font-bold text-indigo-600">Notes App</h1>
            <div className="flex items-center gap-4">
              {isAuthenticated() && user ? (
                <>
                  <span className="text-gray-700">Hello, <strong>{user.username}</strong></span>
                  <button
                    onClick={() => router.push('/notes/new')}
                    className="flex items-center gap-2 bg-indigo-600 text-white px-4 py-2 rounded-lg hover:bg-indigo-700 transition"
                  >
                    <PlusCircle size={20} />
                    New Note
                  </button>
                  <button
                    onClick={handleLogout}
                    className="flex items-center gap-2 bg-red-600 text-white px-4 py-2 rounded-lg hover:bg-red-700 transition"
                  >
                    <LogOut size={20} />
                    Logout
                  </button>
                </>
              ) : (
                <>
                  <button
                    onClick={() => router.push('/login')}
                    className="bg-indigo-600 text-white px-4 py-2 rounded-lg hover:bg-indigo-700 transition"
                  >
                    Login
                  </button>
                  <button
                    onClick={() => router.push('/register')}
                    className="bg-gray-600 text-white px-4 py-2 rounded-lg hover:bg-gray-700 transition"
                  >
                    Register
                  </button>
                </>
              )}
            </div>
          </div>
        </div>
      </nav>

      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <h2 className="text-3xl font-bold text-gray-800 mb-6">My Notes</h2>
        
        {notes.length === 0 ? (
          <div className="text-center py-12">
            <p className="text-gray-500 text-lg">No notes yet. Create your first note!</p>
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {notes.map((note) => (
              <div key={note.id} className="bg-white rounded-lg shadow-md overflow-hidden hover:shadow-xl transition">
                {note.image_url && (
                  <img 
                    src={note.image_url} 
                    alt={note.title}
                    className="w-full h-48 object-cover"
                  />
                )}
                <div className="p-6">
                  <h3 className="text-xl font-semibold text-gray-800 mb-2">{note.title}</h3>
                  <p className="text-gray-600 mb-4 line-clamp-3">{note.content}</p>
                  <div className="flex items-center justify-between text-sm text-gray-500 mb-4">
                    <span>By: {note.username}</span>
                    <span>{new Date(note.created_at).toLocaleDateString()}</span>
                  </div>
                  <div className="flex gap-2">
                    <button
                      onClick={() => router.push(`/notes/${note.id}`)}
                      className="flex-1 flex items-center justify-center gap-2 bg-indigo-600 text-white px-4 py-2 rounded-lg hover:bg-indigo-700 transition"
                    >
                      <Eye size={18} />
                      View
                    </button>
                    {user && user.id === note.user_id && (
                      <button
                        onClick={() => handleDelete(note.id)}
                        className="flex items-center justify-center gap-2 bg-red-600 text-white px-4 py-2 rounded-lg hover:bg-red-700 transition"
                      >
                        <Trash2 size={18} />
                      </button>
                    )}
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}
      </main>
    </div>
  );
}
