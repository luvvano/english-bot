import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Plus, Edit, Trash2, BookOpen, Eye, EyeOff, Crown, GripVertical } from 'lucide-react'
import { chainsApi } from '../api/client'
import SearchInput from '../components/SearchInput'
import Badge from '../components/Badge'
import ConfirmDialog from '../components/ConfirmDialog'

export default function Chains() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [search, setSearch] = useState('')
  const [filter, setFilter] = useState<'all' | 'published' | 'draft'>('all')
  const [deleteId, setDeleteId] = useState<number | null>(null)
  const [draggedIndex, setDraggedIndex] = useState<number | null>(null)
  const [dragOverIndex, setDragOverIndex] = useState<number | null>(null)

  const { data: chains = [], isLoading } = useQuery({
    queryKey: ['chains'],
    queryFn: () => chainsApi.list().then(res => res.data),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => chainsApi.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['chains'] })
      setDeleteId(null)
    },
  })

  const reorderMutation = useMutation({
    mutationFn: (ids: number[]) => chainsApi.reorder(ids),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['chains'] })
    },
  })

  const filteredChains = chains.filter(chain => {
    const matchesSearch = 
      chain.title.toLowerCase().includes(search.toLowerCase()) ||
      chain.description?.toLowerCase().includes(search.toLowerCase())
    
    const matchesFilter = 
      filter === 'all' ||
      (filter === 'published' && chain.is_published) ||
      (filter === 'draft' && !chain.is_published)
    
    return matchesSearch && matchesFilter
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

    const newChains = [...filteredChains]
    const [draggedChain] = newChains.splice(draggedIndex, 1)
    newChains.splice(dropIndex, 0, draggedChain)
    
    const ids = newChains.map(c => c.id)
    reorderMutation.mutate(ids)
    
    setDraggedIndex(null)
    setDragOverIndex(null)
  }

  const difficultyColors = {
    beginner: 'success',
    intermediate: 'warning',
    advanced: 'danger',
  } as const

  return (
    <div>
      <div className="flex justify-between items-center mb-8">
        <h1 className="text-2xl font-bold">Lesson Chains</h1>
        <Link
          to="/chains/new"
          className="flex items-center gap-2 bg-blue-600 text-white px-4 py-2 rounded-md hover:bg-blue-700"
        >
          <Plus className="w-5 h-5" />
          New Chain
        </Link>
      </div>

      <div className="flex gap-4 mb-6">
        <SearchInput
          value={search}
          onChange={setSearch}
          placeholder="Search chains..."
          className="w-64"
        />
        
        <div className="flex rounded-md border overflow-hidden">
          {(['all', 'published', 'draft'] as const).map(value => (
            <button
              key={value}
              onClick={() => setFilter(value)}
              className={`px-4 py-2 text-sm ${
                filter === value
                  ? 'bg-blue-600 text-white'
                  : 'bg-white hover:bg-gray-50'
              }`}
            >
              {value.charAt(0).toUpperCase() + value.slice(1)}
            </button>
          ))}
        </div>
      </div>

      <div className="bg-white rounded-lg shadow overflow-hidden">
        {isLoading ? (
          <div className="p-8 text-center text-gray-500">Loading...</div>
        ) : filteredChains.length === 0 ? (
          <div className="p-8 text-center text-gray-500">
            {search || filter !== 'all'
              ? 'No chains match your search'
              : 'No chains yet. Create your first chain!'}
          </div>
        ) : (
          <table className="w-full">
            <thead className="bg-gray-50 border-b">
              <tr>
                <th className="w-10"></th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Chain
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Difficulty
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Lessons
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Status
                </th>
                <th className="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Actions
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-200">
              {filteredChains.map((chain, index) => (
                <tr
                  key={chain.id}
                  draggable
                  onDragStart={() => handleDragStart(index)}
                  onDragOver={(e) => handleDragOver(e, index)}
                  onDragEnd={() => { setDraggedIndex(null); setDragOverIndex(null) }}
                  onDrop={() => handleDrop(index)}
                  className={`hover:bg-gray-50 ${
                    draggedIndex === index ? 'opacity-50' : ''
                  } ${
                    dragOverIndex === index && draggedIndex !== index
                      ? 'border-t-2 border-blue-500'
                      : ''
                  }`}
                >
                  <td className="pl-2">
                    <div className="cursor-grab active:cursor-grabbing p-1 text-gray-400 hover:text-gray-600">
                      <GripVertical className="w-5 h-5" />
                    </div>
                  </td>
                  <td className="px-6 py-4">
                    <div className="flex items-center gap-3">
                      {chain.cover_image_url ? (
                        <img
                          src={chain.cover_image_url}
                          alt=""
                          className="w-12 h-12 rounded-lg object-cover"
                        />
                      ) : (
                        <div className="w-12 h-12 rounded-lg bg-gray-200 flex items-center justify-center">
                          <BookOpen className="w-6 h-6 text-gray-400" />
                        </div>
                      )}
                      <div>
                        <div className="font-medium flex items-center gap-2">
                          {chain.title}
                          {chain.is_premium && (
                            <Crown className="w-4 h-4 text-yellow-500" />
                          )}
                        </div>
                        <div className="text-sm text-gray-500 truncate max-w-xs">
                          {chain.description || 'No description'}
                        </div>
                      </div>
                    </div>
                  </td>
                  <td className="px-6 py-4">
                    <Badge variant={difficultyColors[chain.difficulty]}>
                      {chain.difficulty}
                    </Badge>
                  </td>
                  <td className="px-6 py-4 text-sm text-gray-500">
                    {chain.lessons_count} lessons
                  </td>
                  <td className="px-6 py-4">
                    {chain.is_published ? (
                      <Badge variant="success">
                        <Eye className="w-3 h-3 mr-1" />
                        Published
                      </Badge>
                    ) : (
                      <Badge variant="default">
                        <EyeOff className="w-3 h-3 mr-1" />
                        Draft
                      </Badge>
                    )}
                  </td>
                  <td className="px-6 py-4">
                    <div className="flex justify-end gap-2">
                      <Link
                        to={`/chains/${chain.id}/lessons`}
                        className="p-2 text-gray-500 hover:text-blue-600 hover:bg-blue-50 rounded"
                        title="Manage Lessons"
                      >
                        <BookOpen className="w-5 h-5" />
                      </Link>
                      <button
                        onClick={() => navigate(`/chains/${chain.id}`)}
                        className="p-2 text-gray-500 hover:text-blue-600 hover:bg-blue-50 rounded"
                        title="Edit"
                      >
                        <Edit className="w-5 h-5" />
                      </button>
                      <button
                        onClick={() => setDeleteId(chain.id)}
                        className="p-2 text-gray-500 hover:text-red-600 hover:bg-red-50 rounded"
                        title="Delete"
                      >
                        <Trash2 className="w-5 h-5" />
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      <ConfirmDialog
        isOpen={deleteId !== null}
        onClose={() => setDeleteId(null)}
        onConfirm={() => deleteId && deleteMutation.mutate(deleteId)}
        title="Delete Chain"
        message="Are you sure you want to delete this chain? This will also delete all lessons and tests associated with it. This action cannot be undone."
        confirmText="Delete"
        isLoading={deleteMutation.isPending}
      />
    </div>
  )
}
