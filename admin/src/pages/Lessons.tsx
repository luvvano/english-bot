import { useState } from 'react'
import { useParams, useNavigate, Link } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Plus, Edit, Trash2, ArrowLeft, FileText, Clock, GripVertical } from 'lucide-react'
import { chainsApi, lessonsApi } from '../api/client'
import Modal from '../components/Modal'
import ConfirmDialog from '../components/ConfirmDialog'

export default function Lessons() {
  const { chainId } = useParams<{ chainId: string }>()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [isCreateModalOpen, setIsCreateModalOpen] = useState(false)
  const [deleteId, setDeleteId] = useState<number | null>(null)
  const [newLessonTitle, setNewLessonTitle] = useState('')
  const [draggedIndex, setDraggedIndex] = useState<number | null>(null)
  const [dragOverIndex, setDragOverIndex] = useState<number | null>(null)

  const { data: chain } = useQuery({
    queryKey: ['chain', chainId],
    queryFn: () => chainsApi.get(Number(chainId)).then(res => res.data),
  })

  const { data: lessons = [], isLoading } = useQuery({
    queryKey: ['lessons', chainId],
    queryFn: () => lessonsApi.list(Number(chainId)).then(res => res.data),
  })

  const createMutation = useMutation({
    mutationFn: (title: string) => lessonsApi.create(Number(chainId), { title, content: '' }),
    onSuccess: (res) => {
      queryClient.invalidateQueries({ queryKey: ['lessons', chainId] })
      setIsCreateModalOpen(false)
      setNewLessonTitle('')
      navigate(`/lessons/${res.data.id}`)
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => lessonsApi.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['lessons', chainId] })
      setDeleteId(null)
    },
  })

  const reorderMutation = useMutation({
    mutationFn: (ids: number[]) => lessonsApi.reorder(Number(chainId), ids),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['lessons', chainId] })
    },
  })

  const handleDragStart = (index: number) => {
    setDraggedIndex(index)
  }

  const handleDragOver = (e: React.DragEvent, index: number) => {
    e.preventDefault()
    setDragOverIndex(index)
  }

  const handleDrop = (dropIndex: number) => {
    if (draggedIndex === null || draggedIndex === dropIndex) {
      setDraggedIndex(null)
      setDragOverIndex(null)
      return
    }

    const newLessons = [...lessons]
    const [draggedLesson] = newLessons.splice(draggedIndex, 1)
    newLessons.splice(dropIndex, 0, draggedLesson)
    
    const ids = newLessons.map(l => l.id)
    reorderMutation.mutate(ids)
    
    setDraggedIndex(null)
    setDragOverIndex(null)
  }

  const handleCreateSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (newLessonTitle.trim()) {
      createMutation.mutate(newLessonTitle.trim())
    }
  }

  return (
    <div>
      <div className="flex items-center gap-4 mb-8">
        <button
          onClick={() => navigate('/chains')}
          className="p-2 hover:bg-gray-100 rounded-lg"
        >
          <ArrowLeft className="w-5 h-5" />
        </button>
        <div>
          <h1 className="text-2xl font-bold">Lessons</h1>
          {chain && (
            <p className="text-gray-500">{chain.title}</p>
          )}
        </div>
        <div className="flex-1" />
        <button
          onClick={() => setIsCreateModalOpen(true)}
          className="flex items-center gap-2 bg-blue-600 text-white px-4 py-2 rounded-md hover:bg-blue-700"
        >
          <Plus className="w-5 h-5" />
          New Lesson
        </button>
      </div>

      <div className="bg-white rounded-lg shadow">
        {isLoading ? (
          <div className="p-8 text-center text-gray-500">Loading...</div>
        ) : lessons.length === 0 ? (
          <div className="p-8 text-center text-gray-500">
            <FileText className="w-12 h-12 mx-auto mb-2 text-gray-300" />
            <p>No lessons yet</p>
            <button
              onClick={() => setIsCreateModalOpen(true)}
              className="text-blue-600 hover:underline text-sm mt-2"
            >
              Create your first lesson
            </button>
          </div>
        ) : (
          <div className="divide-y">
            {lessons.map((lesson, index) => (
              <div
                key={lesson.id}
                draggable
                onDragStart={() => handleDragStart(index)}
                onDragOver={(e) => handleDragOver(e, index)}
                onDragEnd={() => { setDraggedIndex(null); setDragOverIndex(null) }}
                onDrop={() => handleDrop(index)}
                className={`flex items-center p-4 hover:bg-gray-50 ${
                  draggedIndex === index ? 'opacity-50' : ''
                } ${
                  dragOverIndex === index && draggedIndex !== index
                    ? 'border-t-2 border-blue-500'
                    : ''
                }`}
              >
                <div className="cursor-grab active:cursor-grabbing p-2 text-gray-400 hover:text-gray-600">
                  <GripVertical className="w-5 h-5" />
                </div>
                
                <div className="flex-1 min-w-0 ml-2">
                  <div className="font-medium">{lesson.title}</div>
                  <div className="flex items-center gap-4 text-sm text-gray-500 mt-1">
                    <span className="flex items-center gap-1">
                      <Clock className="w-4 h-4" />
                      {lesson.duration_minutes || 0} min
                    </span>
                    {lesson.video_note_file_id && (
                      <span className="text-green-600">📹 Has video note</span>
                    )}
                  </div>
                </div>

                <div className="flex items-center gap-2">
                  <Link
                    to={`/lessons/${lesson.id}/tests`}
                    className="px-3 py-1 text-sm text-gray-600 hover:text-blue-600 hover:bg-blue-50 rounded"
                  >
                    Tests
                  </Link>
                  <Link
                    to={`/lessons/${lesson.id}`}
                    className="p-2 text-gray-500 hover:text-blue-600 hover:bg-blue-50 rounded"
                    title="Edit"
                  >
                    <Edit className="w-5 h-5" />
                  </Link>
                  <button
                    onClick={() => setDeleteId(lesson.id)}
                    className="p-2 text-gray-500 hover:text-red-600 hover:bg-red-50 rounded"
                    title="Delete"
                  >
                    <Trash2 className="w-5 h-5" />
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Create Modal */}
      <Modal
        isOpen={isCreateModalOpen}
        onClose={() => setIsCreateModalOpen(false)}
        title="Create New Lesson"
        size="sm"
      >
        <form onSubmit={handleCreateSubmit}>
          <div className="mb-4">
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Lesson Title
            </label>
            <input
              type="text"
              value={newLessonTitle}
              onChange={(e) => setNewLessonTitle(e.target.value)}
              className="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="e.g., Introduction to Business Vocabulary"
              autoFocus
            />
          </div>
          <div className="flex justify-end gap-3">
            <button
              type="button"
              onClick={() => setIsCreateModalOpen(false)}
              className="px-4 py-2 text-gray-700 bg-gray-100 rounded-md hover:bg-gray-200"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={!newLessonTitle.trim() || createMutation.isPending}
              className="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 disabled:opacity-50"
            >
              {createMutation.isPending ? 'Creating...' : 'Create & Edit'}
            </button>
          </div>
        </form>
      </Modal>

      {/* Delete Confirmation */}
      <ConfirmDialog
        isOpen={deleteId !== null}
        onClose={() => setDeleteId(null)}
        onConfirm={() => deleteId && deleteMutation.mutate(deleteId)}
        title="Delete Lesson"
        message="Are you sure you want to delete this lesson? This will also delete all tests associated with it. This action cannot be undone."
        confirmText="Delete"
        isLoading={deleteMutation.isPending}
      />
    </div>
  )
}
