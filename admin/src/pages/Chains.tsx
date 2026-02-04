import { Link } from 'react-router-dom'
import { Plus } from 'lucide-react'

export default function Chains() {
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

      <div className="bg-white rounded-lg shadow">
        <div className="p-6 text-center text-gray-500">
          No chains yet. Create your first chain!
        </div>
      </div>
    </div>
  )
}
