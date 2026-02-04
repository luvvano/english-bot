import { useState, useEffect } from 'react'
import { useParams, useNavigate, Link } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { ArrowLeft, Save, BookOpen, Plus, Edit } from 'lucide-react'
import { chainsApi, lessonsApi, Chain, Lesson } from '../api/client'
import ImageUpload from '../components/ImageUpload'
import DraggableList from '../components/DraggableList'

export default function ChainEdit() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const isNew = !id || id === 'new'

  const [formData, setFormData] = useState<Partial<Chain>>({
    title: '',
    description: '',
    slug: '',
    difficulty: 'beginner',
    is_premium: false,
    is_published: false,
  })
  const [coverFile, setCoverFile] = useState<File | null>(null)
  const [errors, setErrors] = useState<Record<string, string>>({})

  const { data: chain, isLoading } = useQuery({
    queryKey: ['chain', id],
    queryFn: () => chainsApi.get(Number(id)).then(res => res.data),
    enabled: !isNew,
  })

  const { data: lessons = [] } = useQuery({
    queryKey: ['chain-lessons', id],
    queryFn: () => lessonsApi.list(Number(id)).then(res => res.data),
    enabled: !isNew,
  })

  useEffect(() => {
    if (chain) {
      setFormData({
        title: chain.title,
        description: chain.description,
        slug: chain.slug,
        difficulty: chain.difficulty,
        is_premium: chain.is_premium,
        is_published: chain.is_published,
      })
    }
  }, [chain])

  const saveMutation = useMutation({
    mutationFn: async (data: Partial<Chain>) => {
      if (isNew) {
        const res = await chainsApi.create(data)
        return res.data
      } else {
        const res = await chainsApi.update(Number(id), data)
        return res.data
      }
    },
    onSuccess: async (savedChain) => {
      if (coverFile) {
        await chainsApi.uploadCover(savedChain.id, coverFile)
      }
      queryClient.invalidateQueries({ queryKey: ['chains'] })
      queryClient.invalidateQueries({ queryKey: ['chain', String(savedChain.id)] })
      navigate('/chains')
    },
  })

  const reorderLessonsMutation = useMutation({
    mutationFn: (ids: number[]) => lessonsApi.reorder(Number(id), ids),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['chain-lessons', id] })
    },
  })

  const generateSlug = (title: string) => {
    return title
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/^-|-$/g, '')
  }

  const handleTitleChange = (title: string) => {
    setFormData(prev => ({
      ...prev,
      title,
      slug: prev.slug || generateSlug(title),
    }))
  }

  const validate = () => {
    const newErrors: Record<string, string> = {}
    if (!formData.title?.trim()) newErrors.title = 'Title is required'
    if (!formData.slug?.trim()) newErrors.slug = 'Slug is required'
    setErrors(newErrors)
    return Object.keys(newErrors).length === 0
  }

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (validate()) {
      saveMutation.mutate(formData)
    }
  }

  const handleLessonsReorder = (reorderedLessons: Lesson[]) => {
    const ids = reorderedLessons.map(l => l.id)
    reorderLessonsMutation.mutate(ids)
  }

  if (!isNew && isLoading) {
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
          onClick={() => navigate('/chains')}
          className="p-2 hover:bg-gray-100 rounded-lg"
        >
          <ArrowLeft className="w-5 h-5" />
        </button>
        <h1 className="text-2xl font-bold">
          {isNew ? 'Create Chain' : 'Edit Chain'}
        </h1>
      </div>

      <form onSubmit={handleSubmit}>
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* Main Form */}
          <div className="lg:col-span-2 space-y-6">
            <div className="bg-white rounded-lg shadow p-6 space-y-6">
              <h2 className="text-lg font-semibold">Chain Details</h2>
              
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Title *
                </label>
                <input
                  type="text"
                  value={formData.title || ''}
                  onChange={(e) => handleTitleChange(e.target.value)}
                  className={`w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 ${
                    errors.title ? 'border-red-500' : ''
                  }`}
                  placeholder="e.g., Business English Basics"
                />
                {errors.title && (
                  <p className="mt-1 text-sm text-red-500">{errors.title}</p>
                )}
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Slug *
                </label>
                <div className="flex items-center">
                  <span className="px-3 py-2 bg-gray-100 border border-r-0 rounded-l-md text-gray-500">
                    /chain/
                  </span>
                  <input
                    type="text"
                    value={formData.slug || ''}
                    onChange={(e) => setFormData(prev => ({ ...prev, slug: e.target.value }))}
                    className={`flex-1 px-3 py-2 border rounded-r-md focus:outline-none focus:ring-2 focus:ring-blue-500 ${
                      errors.slug ? 'border-red-500' : ''
                    }`}
                    placeholder="business-english-basics"
                  />
                </div>
                {errors.slug && (
                  <p className="mt-1 text-sm text-red-500">{errors.slug}</p>
                )}
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Description
                </label>
                <textarea
                  value={formData.description || ''}
                  onChange={(e) => setFormData(prev => ({ ...prev, description: e.target.value }))}
                  rows={4}
                  className="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                  placeholder="Describe what students will learn in this chain..."
                />
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Difficulty
                  </label>
                  <select
                    value={formData.difficulty || 'beginner'}
                    onChange={(e) => setFormData(prev => ({ ...prev, difficulty: e.target.value as Chain['difficulty'] }))}
                    className="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                  >
                    <option value="beginner">Beginner</option>
                    <option value="intermediate">Intermediate</option>
                    <option value="advanced">Advanced</option>
                  </select>
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Cover Image
                  </label>
                  <ImageUpload
                    value={chain?.cover_image_url}
                    onChange={setCoverFile}
                  />
                </div>
              </div>
            </div>

            {/* Lessons Section (only for existing chains) */}
            {!isNew && (
              <div className="bg-white rounded-lg shadow p-6">
                <div className="flex items-center justify-between mb-4">
                  <h2 className="text-lg font-semibold">Lessons</h2>
                  <Link
                    to={`/chains/${id}/lessons`}
                    className="flex items-center gap-2 text-blue-600 hover:text-blue-700 text-sm"
                  >
                    <Plus className="w-4 h-4" />
                    Add Lesson
                  </Link>
                </div>

                {lessons.length === 0 ? (
                  <div className="text-center py-8 text-gray-500">
                    <BookOpen className="w-12 h-12 mx-auto mb-2 text-gray-300" />
                    <p>No lessons yet</p>
                    <Link
                      to={`/chains/${id}/lessons`}
                      className="text-blue-600 hover:underline text-sm"
                    >
                      Add your first lesson
                    </Link>
                  </div>
                ) : (
                  <DraggableList
                    items={lessons}
                    keyExtractor={(lesson) => lesson.id}
                    onReorder={handleLessonsReorder}
                    renderItem={(lesson) => (
                      <div className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
                        <div>
                          <div className="font-medium">{lesson.title}</div>
                          <div className="text-sm text-gray-500">
                            {lesson.duration_minutes} min
                          </div>
                        </div>
                        <div className="flex items-center gap-2">
                          <Link
                            to={`/lessons/${lesson.id}`}
                            className="p-1 text-gray-500 hover:text-blue-600"
                          >
                            <Edit className="w-4 h-4" />
                          </Link>
                        </div>
                      </div>
                    )}
                  />
                )}
              </div>
            )}
          </div>

          {/* Sidebar */}
          <div className="space-y-6">
            <div className="bg-white rounded-lg shadow p-6 space-y-4">
              <h2 className="text-lg font-semibold">Publishing</h2>

              <div className="flex items-center justify-between">
                <label className="text-sm font-medium text-gray-700">
                  Premium Content
                </label>
                <button
                  type="button"
                  onClick={() => setFormData(prev => ({ ...prev, is_premium: !prev.is_premium }))}
                  className={`relative w-11 h-6 rounded-full transition-colors ${
                    formData.is_premium ? 'bg-yellow-500' : 'bg-gray-200'
                  }`}
                >
                  <span
                    className={`absolute top-0.5 left-0.5 w-5 h-5 bg-white rounded-full shadow transition-transform ${
                      formData.is_premium ? 'translate-x-5' : ''
                    }`}
                  />
                </button>
              </div>

              <div className="flex items-center justify-between">
                <label className="text-sm font-medium text-gray-700">
                  Published
                </label>
                <button
                  type="button"
                  onClick={() => setFormData(prev => ({ ...prev, is_published: !prev.is_published }))}
                  className={`relative w-11 h-6 rounded-full transition-colors ${
                    formData.is_published ? 'bg-green-500' : 'bg-gray-200'
                  }`}
                >
                  <span
                    className={`absolute top-0.5 left-0.5 w-5 h-5 bg-white rounded-full shadow transition-transform ${
                      formData.is_published ? 'translate-x-5' : ''
                    }`}
                  />
                </button>
              </div>

              <hr />

              <button
                type="submit"
                disabled={saveMutation.isPending}
                className="w-full flex items-center justify-center gap-2 bg-blue-600 text-white px-4 py-2 rounded-md hover:bg-blue-700 disabled:opacity-50"
              >
                <Save className="w-5 h-5" />
                {saveMutation.isPending ? 'Saving...' : 'Save Chain'}
              </button>
            </div>

            {!isNew && chain && (
              <div className="bg-white rounded-lg shadow p-6">
                <h2 className="text-lg font-semibold mb-4">Info</h2>
                <dl className="space-y-2 text-sm">
                  <div className="flex justify-between">
                    <dt className="text-gray-500">Created</dt>
                    <dd>{new Date(chain.created_at).toLocaleDateString()}</dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-gray-500">Updated</dt>
                    <dd>{new Date(chain.updated_at).toLocaleDateString()}</dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-gray-500">Lessons</dt>
                    <dd>{chain.lessons_count}</dd>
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
