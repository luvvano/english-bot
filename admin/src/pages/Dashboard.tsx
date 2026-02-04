import { Users, BookOpen, FileText, TrendingUp } from 'lucide-react'

const stats = [
  { name: 'Total Users', value: '0', icon: Users, color: 'bg-blue-500' },
  { name: 'Premium Users', value: '0', icon: TrendingUp, color: 'bg-green-500' },
  { name: 'Total Chains', value: '0', icon: BookOpen, color: 'bg-purple-500' },
  { name: 'Total Lessons', value: '0', icon: FileText, color: 'bg-orange-500' },
]

export default function Dashboard() {
  return (
    <div>
      <h1 className="text-2xl font-bold mb-8">Dashboard</h1>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        {stats.map((stat) => (
          <div key={stat.name} className="bg-white rounded-lg shadow p-6">
            <div className="flex items-center gap-4">
              <div className={`${stat.color} p-3 rounded-lg`}>
                <stat.icon className="w-6 h-6 text-white" />
              </div>
              <div>
                <p className="text-gray-500 text-sm">{stat.name}</p>
                <p className="text-2xl font-bold">{stat.value}</p>
              </div>
            </div>
          </div>
        ))}
      </div>

      <div className="mt-8 bg-white rounded-lg shadow p-6">
        <h2 className="text-lg font-semibold mb-4">Recent Activity</h2>
        <p className="text-gray-500">No activity yet</p>
      </div>
    </div>
  )
}
