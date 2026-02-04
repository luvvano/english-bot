import { useState } from 'react'
import { Eye, Edit3, Bold, Italic, Link, List, ListOrdered, Code } from 'lucide-react'

interface MarkdownEditorProps {
  value: string
  onChange: (value: string) => void
  placeholder?: string
  className?: string
  minHeight?: string
}

export default function MarkdownEditor({
  value,
  onChange,
  placeholder = 'Enter content in Markdown...',
  className = '',
  minHeight = '300px',
}: MarkdownEditorProps) {
  const [isPreview, setIsPreview] = useState(false)

  const insertMarkdown = (prefix: string, suffix: string = '') => {
    const textarea = document.querySelector('textarea[data-markdown-editor]') as HTMLTextAreaElement
    if (!textarea) return

    const start = textarea.selectionStart
    const end = textarea.selectionEnd
    const selectedText = value.substring(start, end)
    
    const newValue = 
      value.substring(0, start) + 
      prefix + selectedText + suffix + 
      value.substring(end)
    
    onChange(newValue)
    
    // Set cursor position after insert
    setTimeout(() => {
      textarea.focus()
      const newPos = start + prefix.length + selectedText.length + suffix.length
      textarea.setSelectionRange(newPos, newPos)
    }, 0)
  }

  const toolbar = [
    { icon: Bold, action: () => insertMarkdown('**', '**'), title: 'Bold' },
    { icon: Italic, action: () => insertMarkdown('*', '*'), title: 'Italic' },
    { icon: Code, action: () => insertMarkdown('`', '`'), title: 'Code' },
    { icon: Link, action: () => insertMarkdown('[', '](url)'), title: 'Link' },
    { icon: List, action: () => insertMarkdown('\n- '), title: 'Bullet List' },
    { icon: ListOrdered, action: () => insertMarkdown('\n1. '), title: 'Numbered List' },
  ]

  // Simple markdown to HTML converter
  const renderMarkdown = (text: string): string => {
    return text
      // Headers
      .replace(/^### (.+)$/gm, '<h3 class="text-lg font-semibold mt-4 mb-2">$1</h3>')
      .replace(/^## (.+)$/gm, '<h2 class="text-xl font-semibold mt-4 mb-2">$1</h2>')
      .replace(/^# (.+)$/gm, '<h1 class="text-2xl font-bold mt-4 mb-2">$1</h1>')
      // Bold & Italic
      .replace(/\*\*\*(.+?)\*\*\*/g, '<strong><em>$1</em></strong>')
      .replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
      .replace(/\*(.+?)\*/g, '<em>$1</em>')
      // Code
      .replace(/```([\s\S]*?)```/g, '<pre class="bg-gray-100 p-3 rounded my-2 overflow-x-auto"><code>$1</code></pre>')
      .replace(/`(.+?)`/g, '<code class="bg-gray-100 px-1 rounded">$1</code>')
      // Links
      .replace(/\[(.+?)\]\((.+?)\)/g, '<a href="$2" class="text-blue-600 hover:underline" target="_blank">$1</a>')
      // Lists
      .replace(/^\d+\. (.+)$/gm, '<li class="ml-6 list-decimal">$1</li>')
      .replace(/^- (.+)$/gm, '<li class="ml-6 list-disc">$1</li>')
      // Line breaks
      .replace(/\n\n/g, '</p><p class="my-2">')
      .replace(/\n/g, '<br>')
  }

  return (
    <div className={`border rounded-lg overflow-hidden ${className}`}>
      <div className="flex items-center justify-between border-b bg-gray-50 px-3 py-2">
        <div className="flex items-center gap-1">
          {toolbar.map((item, index) => (
            <button
              key={index}
              type="button"
              onClick={item.action}
              disabled={isPreview}
              title={item.title}
              className="p-1.5 rounded hover:bg-gray-200 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <item.icon className="w-4 h-4" />
            </button>
          ))}
        </div>
        
        <div className="flex items-center border rounded overflow-hidden">
          <button
            type="button"
            onClick={() => setIsPreview(false)}
            className={`px-3 py-1 text-sm flex items-center gap-1 ${
              !isPreview ? 'bg-white' : 'bg-gray-100 text-gray-500'
            }`}
          >
            <Edit3 className="w-3 h-3" />
            Edit
          </button>
          <button
            type="button"
            onClick={() => setIsPreview(true)}
            className={`px-3 py-1 text-sm flex items-center gap-1 ${
              isPreview ? 'bg-white' : 'bg-gray-100 text-gray-500'
            }`}
          >
            <Eye className="w-3 h-3" />
            Preview
          </button>
        </div>
      </div>
      
      {isPreview ? (
        <div
          className="p-4 prose prose-sm max-w-none"
          style={{ minHeight }}
          dangerouslySetInnerHTML={{ __html: renderMarkdown(value) || '<p class="text-gray-400">Nothing to preview</p>' }}
        />
      ) : (
        <textarea
          data-markdown-editor
          value={value}
          onChange={(e) => onChange(e.target.value)}
          placeholder={placeholder}
          className="w-full p-4 resize-none focus:outline-none font-mono text-sm"
          style={{ minHeight }}
        />
      )}
    </div>
  )
}
