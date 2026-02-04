import { useState, useRef, useCallback } from 'react'
import { GripVertical } from 'lucide-react'

interface DraggableListProps<T> {
  items: T[]
  keyExtractor: (item: T) => string | number
  renderItem: (item: T, index: number) => React.ReactNode
  onReorder: (items: T[]) => void
  className?: string
}

export default function DraggableList<T>({
  items,
  keyExtractor,
  renderItem,
  onReorder,
  className = '',
}: DraggableListProps<T>) {
  const [draggedIndex, setDraggedIndex] = useState<number | null>(null)
  const [dragOverIndex, setDragOverIndex] = useState<number | null>(null)
  const containerRef = useRef<HTMLDivElement>(null)

  const handleDragStart = useCallback((e: React.DragEvent, index: number) => {
    setDraggedIndex(index)
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('text/plain', String(index))
  }, [])

  const handleDragOver = useCallback((e: React.DragEvent, index: number) => {
    e.preventDefault()
    e.dataTransfer.dropEffect = 'move'
    setDragOverIndex(index)
  }, [])

  const handleDragEnd = useCallback(() => {
    setDraggedIndex(null)
    setDragOverIndex(null)
  }, [])

  const handleDrop = useCallback((e: React.DragEvent, dropIndex: number) => {
    e.preventDefault()
    const dragIndex = draggedIndex
    
    if (dragIndex === null || dragIndex === dropIndex) {
      handleDragEnd()
      return
    }

    const newItems = [...items]
    const [draggedItem] = newItems.splice(dragIndex, 1)
    newItems.splice(dropIndex, 0, draggedItem)
    
    onReorder(newItems)
    handleDragEnd()
  }, [items, draggedIndex, onReorder, handleDragEnd])

  return (
    <div ref={containerRef} className={`space-y-2 ${className}`}>
      {items.map((item, index) => (
        <div
          key={keyExtractor(item)}
          draggable
          onDragStart={(e) => handleDragStart(e, index)}
          onDragOver={(e) => handleDragOver(e, index)}
          onDragEnd={handleDragEnd}
          onDrop={(e) => handleDrop(e, index)}
          className={`flex items-center gap-2 ${
            draggedIndex === index ? 'opacity-50' : ''
          } ${
            dragOverIndex === index && draggedIndex !== index
              ? 'border-t-2 border-blue-500'
              : ''
          }`}
        >
          <div
            className="cursor-grab active:cursor-grabbing p-1 text-gray-400 hover:text-gray-600"
            onMouseDown={(e) => e.stopPropagation()}
          >
            <GripVertical className="w-5 h-5" />
          </div>
          <div className="flex-1">
            {renderItem(item, index)}
          </div>
        </div>
      ))}
    </div>
  )
}
