import { useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { 
  Plus, Trash2, ArrowLeft, GripVertical, Check, X,
  FileQuestion, ChevronDown, ChevronUp, Save
} from 'lucide-react'
import { lessonsApi, testsApi, Test, Option } from '../api/client'
import Modal from '../components/Modal'
import ConfirmDialog from '../components/ConfirmDialog'

interface QuestionFormData {
  text: string
  type: 'single' | 'multiple'
  options: { text: string; is_correct: boolean }[]
}

export default function Tests() {
  const { lessonId } = useParams<{ lessonId: string }>()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  
  const [isTestModalOpen, setIsTestModalOpen] = useState(false)
  const [editingTest, setEditingTest] = useState<Test | null>(null)
  const [deleteTestId, setDeleteTestId] = useState<number | null>(null)
  const [expandedTestId, setExpandedTestId] = useState<number | null>(null)
  
  // Test form
  const [testTitle, setTestTitle] = useState('')
  const [testDescription, setTestDescription] = useState('')
  const [passingScore, setPassingScore] = useState(70)
  const [questions, setQuestions] = useState<QuestionFormData[]>([])
  
  // Drag state for questions
  const [draggedQuestionIndex, setDraggedQuestionIndex] = useState<number | null>(null)

  const { data: lesson } = useQuery({
    queryKey: ['lesson', lessonId],
    queryFn: () => lessonsApi.get(Number(lessonId)).then(res => res.data),
  })

  const { data: tests = [], isLoading } = useQuery({
    queryKey: ['tests', lessonId],
    queryFn: () => testsApi.list(Number(lessonId)).then(res => res.data),
  })

  const saveMutation = useMutation({
    mutationFn: (data: Partial<Test>) => {
      if (editingTest) {
        return testsApi.update(editingTest.id, data)
      }
      return testsApi.create(Number(lessonId), data)
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['tests', lessonId] })
      closeModal()
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => testsApi.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['tests', lessonId] })
      setDeleteTestId(null)
    },
  })

  const openCreateModal = () => {
    setEditingTest(null)
    setTestTitle('')
    setTestDescription('')
    setPassingScore(70)
    setQuestions([{ text: '', type: 'single', options: [{ text: '', is_correct: true }, { text: '', is_correct: false }] }])
    setIsTestModalOpen(true)
  }

  const openEditModal = (test: Test) => {
    setEditingTest(test)
    setTestTitle(test.title)
    setTestDescription(test.description || '')
    setPassingScore(test.passing_score)
    setQuestions(test.questions.map(q => ({
      text: q.text,
      type: q.type,
      options: q.options.map(o => ({ text: o.text, is_correct: o.is_correct })),
    })))
    setIsTestModalOpen(true)
  }

  const closeModal = () => {
    setIsTestModalOpen(false)
    setEditingTest(null)
  }

  const addQuestion = () => {
    setQuestions([...questions, {
      text: '',
      type: 'single',
      options: [{ text: '', is_correct: true }, { text: '', is_correct: false }],
    }])
  }

  const removeQuestion = (index: number) => {
    setQuestions(questions.filter((_, i) => i !== index))
  }

  const updateQuestion = (index: number, updates: Partial<QuestionFormData>) => {
    setQuestions(questions.map((q, i) => i === index ? { ...q, ...updates } : q))
  }

  const addOption = (questionIndex: number) => {
    const q = questions[questionIndex]
    updateQuestion(questionIndex, {
      options: [...q.options, { text: '', is_correct: false }],
    })
  }

  const removeOption = (questionIndex: number, optionIndex: number) => {
    const q = questions[questionIndex]
    updateQuestion(questionIndex, {
      options: q.options.filter((_, i) => i !== optionIndex),
    })
  }

  const updateOption = (questionIndex: number, optionIndex: number, updates: Partial<Option>) => {
    const q = questions[questionIndex]
    const newOptions = [...q.options]
    
    if (updates.is_correct && q.type === 'single') {
      // For single-choice, unselect all others
      newOptions.forEach((o, i) => {
        newOptions[i] = { ...o, is_correct: i === optionIndex }
      })
    } else {
      newOptions[optionIndex] = { ...newOptions[optionIndex], ...updates }
    }
    
    updateQuestion(questionIndex, { options: newOptions })
  }

  const handleQuestionDragStart = (index: number) => {
    setDraggedQuestionIndex(index)
  }

  const handleQuestionDrop = (dropIndex: number) => {
    if (draggedQuestionIndex === null || draggedQuestionIndex === dropIndex) {
      setDraggedQuestionIndex(null)
      return
    }

    const newQuestions = [...questions]
    const [dragged] = newQuestions.splice(draggedQuestionIndex, 1)
    newQuestions.splice(dropIndex, 0, dragged)
    setQuestions(newQuestions)
    setDraggedQuestionIndex(null)
  }

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    
    const testData: Partial<Test> = {
      title: testTitle,
      description: testDescription || undefined,
      passing_score: passingScore,
      questions: questions.map((q, i) => ({
        id: 0,
        test_id: 0,
        text: q.text,
        type: q.type,
        order: i,
        options: q.options.map(o => ({
          id: 0,
          text: o.text,
          is_correct: o.is_correct,
        })),
      })),
    }
    
    saveMutation.mutate(testData)
  }

  const handleBack = () => {
    if (lesson?.chain_id) {
      navigate(`/chains/${lesson.chain_id}/lessons`)
    } else {
      navigate('/chains')
    }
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
        <div>
          <h1 className="text-2xl font-bold">Tests</h1>
          {lesson && (
            <p className="text-gray-500">{lesson.title}</p>
          )}
        </div>
        <div className="flex-1" />
        <button
          onClick={openCreateModal}
          className="flex items-center gap-2 bg-blue-600 text-white px-4 py-2 rounded-md hover:bg-blue-700"
        >
          <Plus className="w-5 h-5" />
          New Test
        </button>
      </div>

      <div className="bg-white rounded-lg shadow">
        {isLoading ? (
          <div className="p-8 text-center text-gray-500">Loading...</div>
        ) : tests.length === 0 ? (
          <div className="p-8 text-center text-gray-500">
            <FileQuestion className="w-12 h-12 mx-auto mb-2 text-gray-300" />
            <p>No tests yet</p>
            <button
              onClick={openCreateModal}
              className="text-blue-600 hover:underline text-sm mt-2"
            >
              Create your first test
            </button>
          </div>
        ) : (
          <div className="divide-y">
            {tests.map((test) => (
              <div key={test.id}>
                <div
                  className="flex items-center p-4 hover:bg-gray-50 cursor-pointer"
                  onClick={() => setExpandedTestId(expandedTestId === test.id ? null : test.id)}
                >
                  <div className="flex-1">
                    <div className="font-medium">{test.title}</div>
                    <div className="text-sm text-gray-500">
                      {test.questions.length} questions • Pass: {test.passing_score}%
                    </div>
                  </div>
                  <div className="flex items-center gap-2">
                    <button
                      onClick={(e) => { e.stopPropagation(); openEditModal(test) }}
                      className="px-3 py-1 text-sm text-blue-600 hover:bg-blue-50 rounded"
                    >
                      Edit
                    </button>
                    <button
                      onClick={(e) => { e.stopPropagation(); setDeleteTestId(test.id) }}
                      className="p-2 text-gray-500 hover:text-red-600 hover:bg-red-50 rounded"
                    >
                      <Trash2 className="w-4 h-4" />
                    </button>
                    {expandedTestId === test.id ? (
                      <ChevronUp className="w-5 h-5 text-gray-400" />
                    ) : (
                      <ChevronDown className="w-5 h-5 text-gray-400" />
                    )}
                  </div>
                </div>
                
                {expandedTestId === test.id && (
                  <div className="px-4 pb-4 bg-gray-50">
                    {test.questions.map((question, qIndex) => (
                      <div key={question.id} className="p-3 bg-white rounded-lg mt-2">
                        <div className="font-medium text-sm">
                          {qIndex + 1}. {question.text}
                        </div>
                        <div className="mt-2 space-y-1">
                          {question.options.map((option) => (
                            <div
                              key={option.id}
                              className={`flex items-center gap-2 text-sm ${
                                option.is_correct ? 'text-green-600' : 'text-gray-600'
                              }`}
                            >
                              {option.is_correct ? (
                                <Check className="w-4 h-4" />
                              ) : (
                                <X className="w-4 h-4 text-gray-300" />
                              )}
                              {option.text}
                            </div>
                          ))}
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Test Edit Modal */}
      <Modal
        isOpen={isTestModalOpen}
        onClose={closeModal}
        title={editingTest ? 'Edit Test' : 'Create Test'}
        size="xl"
      >
        <form onSubmit={handleSubmit} className="space-y-6">
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                Test Title *
              </label>
              <input
                type="text"
                value={testTitle}
                onChange={(e) => setTestTitle(e.target.value)}
                className="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                placeholder="e.g., Vocabulary Quiz"
                required
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                Passing Score (%)
              </label>
              <input
                type="number"
                min="1"
                max="100"
                value={passingScore}
                onChange={(e) => setPassingScore(parseInt(e.target.value) || 70)}
                className="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
              />
            </div>
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Description
            </label>
            <textarea
              value={testDescription}
              onChange={(e) => setTestDescription(e.target.value)}
              rows={2}
              className="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="Optional description..."
            />
          </div>

          <div>
            <div className="flex items-center justify-between mb-3">
              <label className="text-sm font-medium text-gray-700">
                Questions ({questions.length})
              </label>
              <button
                type="button"
                onClick={addQuestion}
                className="flex items-center gap-1 text-sm text-blue-600 hover:text-blue-700"
              >
                <Plus className="w-4 h-4" />
                Add Question
              </button>
            </div>

            <div className="space-y-4 max-h-96 overflow-y-auto">
              {questions.map((question, qIndex) => (
                <div
                  key={qIndex}
                  draggable
                  onDragStart={() => handleQuestionDragStart(qIndex)}
                  onDragOver={(e) => e.preventDefault()}
                  onDrop={() => handleQuestionDrop(qIndex)}
                  className={`p-4 border rounded-lg bg-gray-50 ${
                    draggedQuestionIndex === qIndex ? 'opacity-50' : ''
                  }`}
                >
                  <div className="flex items-start gap-2 mb-3">
                    <div className="cursor-grab pt-1 text-gray-400">
                      <GripVertical className="w-5 h-5" />
                    </div>
                    <div className="flex-1">
                      <input
                        type="text"
                        value={question.text}
                        onChange={(e) => updateQuestion(qIndex, { text: e.target.value })}
                        className="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                        placeholder={`Question ${qIndex + 1}`}
                        required
                      />
                    </div>
                    <select
                      value={question.type}
                      onChange={(e) => updateQuestion(qIndex, { type: e.target.value as 'single' | 'multiple' })}
                      className="px-3 py-2 border rounded-md text-sm"
                    >
                      <option value="single">Single choice</option>
                      <option value="multiple">Multiple choice</option>
                    </select>
                    <button
                      type="button"
                      onClick={() => removeQuestion(qIndex)}
                      className="p-2 text-gray-400 hover:text-red-600"
                      disabled={questions.length <= 1}
                    >
                      <Trash2 className="w-4 h-4" />
                    </button>
                  </div>

                  <div className="ml-7 space-y-2">
                    {question.options.map((option, oIndex) => (
                      <div key={oIndex} className="flex items-center gap-2">
                        <input
                          type={question.type === 'single' ? 'radio' : 'checkbox'}
                          checked={option.is_correct}
                          onChange={() => updateOption(qIndex, oIndex, { is_correct: !option.is_correct })}
                          className="w-4 h-4 text-blue-600"
                        />
                        <input
                          type="text"
                          value={option.text}
                          onChange={(e) => updateOption(qIndex, oIndex, { text: e.target.value })}
                          className="flex-1 px-3 py-1.5 border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                          placeholder={`Option ${oIndex + 1}`}
                          required
                        />
                        <button
                          type="button"
                          onClick={() => removeOption(qIndex, oIndex)}
                          className="p-1 text-gray-400 hover:text-red-600"
                          disabled={question.options.length <= 2}
                        >
                          <X className="w-4 h-4" />
                        </button>
                      </div>
                    ))}
                    <button
                      type="button"
                      onClick={() => addOption(qIndex)}
                      className="text-sm text-gray-500 hover:text-blue-600 ml-6"
                    >
                      + Add option
                    </button>
                  </div>
                </div>
              ))}
            </div>
          </div>

          <div className="flex justify-end gap-3 pt-4 border-t">
            <button
              type="button"
              onClick={closeModal}
              className="px-4 py-2 text-gray-700 bg-gray-100 rounded-md hover:bg-gray-200"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={saveMutation.isPending || questions.length === 0}
              className="flex items-center gap-2 px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 disabled:opacity-50"
            >
              <Save className="w-4 h-4" />
              {saveMutation.isPending ? 'Saving...' : 'Save Test'}
            </button>
          </div>
        </form>
      </Modal>

      {/* Delete Confirmation */}
      <ConfirmDialog
        isOpen={deleteTestId !== null}
        onClose={() => setDeleteTestId(null)}
        onConfirm={() => deleteTestId && deleteMutation.mutate(deleteTestId)}
        title="Delete Test"
        message="Are you sure you want to delete this test? This action cannot be undone."
        confirmText="Delete"
        isLoading={deleteMutation.isPending}
      />
    </div>
  )
}
