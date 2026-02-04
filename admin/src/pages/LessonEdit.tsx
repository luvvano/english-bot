import { useState, useEffect } from 'react'
import { useParams, useNavigate, Link } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { ArrowLeft, Save, FileQuestion, Plus } from 'lucide-react'
import { lessonsApi, testsApi, Lesson } from '../api/client'
import MarkdownEditor from '../components/MarkdownEditor'
import VideoUpload from '../components/VideoUpload'

export default function LessonEdit() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const [formData, setFormData] = useState<Partial<Lesson>>({
    title: '',
    content: '',
    duration_minutes: 10,
  })
  const [videoFile, setVideoFile] = useState<File | null>(null)
  const [errors, setErrors] = useState<Record<string, string>>({})

  const { data: lesson, isLoading } = useQuery({
    queryKey: ['lesson', id],
    queryFn: () => lessonsApi.get(Number(id)).then(res => res.data),
  })

  const { data: tests = [] } = useQuery({
    queryKey: ['lesson-tests', id],
    queryFn: () => testsApi.list(Number(id)).then(res => res.data),
  })

  useEffect(() => {
    if (lesson) {
      setFormData({
        title: lesson.title,
        content: lesson.content,
        duration_minutes: lesson.duration_minutes,
      })
    }
  }, [lesson])

  const saveMutation = useMutation({
    mutationFn: async (data: Partial<Lesson>) => {
      const res = await lessonsApi.update(Number(id), data)
      return res.data
    },
    onSuccess: async () => {
      if (videoFile) {
        await lessonsApi.uploadVideoNote(Number(id), videoFile)
      }
      queryClient.invalidateQueries({ queryKey: ['lesson', id] })
      queryClient.invalidateQueries({ queryKey: ['lessons'] })
    },
  })

  const validate = () => {
    const newErrors: Record<string, string> = {}
    if (!formData.title?.trim()) newErrors.title = 'Title is required'
    setErrors(newErrors)
    return Object.keys(newErrors).length === 0
  }

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (validate()) {
      saveMutation.mutate(formData)
    }
  }

  const handleBack = () => {
    if (lesson?.chain_id) {
      navigate(`/chains/${lesson.chain_id}/lessons`)
    } else {
      navigate('/chains')
    }
  }

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="text-gray-500">Loading...</div>
      </div>
    )
  }

  return (
    <div>
      <div className="flex items-center gap-4 mb-8">
        <button
          onClick={handleBack}
          className="p-2 hover:bg-gray-100 rounded-lg"
        >
          <ArrowLeft className="w-5 h-5" />
        </button>
        <h1 className="text-2xl font-bold">Edit Lesson</h1>
      </div>

      <form onSubmit={handleSubmit}>
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* Main Form */}
          <div className="lg:col-span-2 space-y-6">
            <div className="bg-white rounded-lg shadow p-6 space-y-6">
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Title *
                </label>
                <input
                  type="text"
                  value={formData.title || ''}
                  onChange={(e) => setFormData(prev => ({ ...prev, title: e.target.value }))}
                  className={`w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 ${
                    errors.title ? 'border-red-500' : ''
                  }`}
                  placeholder="Lesson title"
                />
                {errors.title && (
                  <p className="mt-1 text-sm text-red-500">{errors.title}</p>
                )}
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Duration (minutes)
                </label>
                <input
                  type="number"
                  min="1"
                  max="120"
                  value={formData.duration_minutes || 10}
                  onChange={(e) => setFormData(prev => ({ ...prev, duration_minutes: parseInt(e.target.value) || 10 }))}
                  className="w-32 px-3 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                />
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  Content
                </label>
                <MarkdownEditor
                  value={formData.content || ''}
                  onChange={(content) => setFormData(prev => ({ ...prev, content }))}
                  placeholder="Write your lesson content in Markdown..."
                  minHeight="400px"
                />
              </div>
            </div>

            {/* Tests Section */}
            <div className="bg-white rounded-lg shadow p-6">
              <div className="flex items-center justify-between mb-4">
                <h2 className="text-lg font-semibold">Tests</h2>
                <Link
                  to={`/lessons/${id}/tests`}
                  className="flex items-center gap-2 text-blue-600 hover:text-blue-700 text-sm"
                >
                  <Plus className="w-4 h-4" />
                  Manage Tests
                </Link>
              </div>

              {tests.length === 0 ? (
                <div className="text-center py-8 text-gray-500">
                  <FileQuestion className="w-12 h-12 mx-auto mb-2 text-gray-300" />
                  <p>No tests yet</p>
                  <Link
                    to={`/lessons/${id}/tests`}
                    className="text-blue-600 hover:underline text-sm"
                  >
                    Add your first test
                  </Link>
                </div>
              ) : (
                <div className="space-y-2">
                  {tests.map((test) => (
                    <Link
                      key={test.id}
                      to={`/lessons/${id}/tests`}
                      className="flex items-center justify-between p-3 bg-gray-50 rounded-lg hover:bg-gray-100"
                    >
                      <div>
                        <div className="font-medium">{test.title}</div>
                        <div className="text-sm text-gray-500">
                          {test.questions.length} questions • Pass: {test.passing_score}%
                        </div>
                      </div>
                    </Link>
                  ))}
                </div>
              )}
            </div>
          </div>

          {/* Sidebar */}
          <div className="space-y-6">
            <div className="bg-white rounded-lg shadow p-6">
              <VideoUpload
                value={lesson?.video_note_url}
                onChange={setVideoFile}
                label="Video Note (кружочек)"
              />
            </div>

            <div className="bg-white rounded-lg shadow p-6 space-y-4">
              <button
                type="submit"
                disabled={saveMutation.isPending}
                className="w-full flex items-center justify-center gap-2 bg-blue-600 text-white px-4 py-2 rounded-md hover:bg-blue-700 disabled:opacity-50"
              >
                <Save className="w-5 h-5" />
                {saveMutation.isPending ? 'Saving...' : 'Save Lesson'}
              </button>

              {saveMutation.isSuccess && (
                <p className="text-sm text-green-600 text-center">
                  Saved successfully!
                </p>
              )}
            </div>

            {lesson && (
              <div className="bg-white rounded-lg shadow p-6">
                <h2 className="text-lg font-semibold mb-4">Info</h2>
                <dl className="space-y-2 text-sm">
                  <div className="flex justify-between">
                    <dt className="text-gray-500">Created</dt>
                    <dd>{new Date(lesson.created_at).toLocaleDateString()}</dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-gray-500">Updated</dt>
                    <dd>{new Date(lesson.updated_at).toLocaleDateString()}</dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-gray-500">Order</dt>
                    <dd>#{lesson.order}</dd>
                  </div>
                </dl>
              </div>
            )}
          </div>
        </div>
      </form>
    </div>
  )
}
