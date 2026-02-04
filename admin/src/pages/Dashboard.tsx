import { useQuery } from '@tanstack/react-query'
import { Users, BookOpen, FileText, TrendingUp, Activity, UserPlus } from 'lucide-react'
import { dashboardApi } from '../api/client'

export default function Dashboard() {
  const { data: stats, isLoading } = useQuery({
    queryKey: ['dashboard-stats'],
    queryFn: () => dashboardApi.getStats().then(res => res.data),
    refetchInterval: 60000, // Refetch every minute
  })

  const statCards = [
    { 
      name: 'Total Users', 
      value: stats?.total_users ?? 0, 
      icon: Users, 
      color: 'bg-blue-500',
      change: stats?.new_users_today ? `+${stats.new_users_today} today` : null,
    },
    { 
      name: 'Premium Users', 
      value: stats?.premium_users ?? 0, 
      icon: TrendingUp, 
      color: 'bg-green-500',
      change: null,
    },
    { 
      name: 'Total Chains', 
      value: stats?.total_chains ?? 0, 
      icon: BookOpen, 
      color: 'bg-purple-500',
      change: null,
    },
    { 
      name: 'Total Lessons', 
      value: stats?.total_lessons ?? 0, 
      icon: FileText, 
      color: 'bg-orange-500',
      change: null,
    },
  ]

  return (
    <div>
      <h1 className="text-2xl font-bold mb-8">Dashboard</h1>

      {isLoading ? (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
          {[...Array(4)].map((_, i) => (
            <div key={i} className="bg-white rounded-lg shadow p-6 animate-pulse">
              <div className="flex items-center gap-4">
                <div className="w-12 h-12 rounded-lg bg-gray-200" />
                <div className="flex-1">
                  <div className="h-4 bg-gray-200 rounded w-20 mb-2" />
                  <div className="h-6 bg-gray-200 rounded w-12" />
                </div>
              </div>
            </div>
          ))}
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
          {statCards.map((stat) => (
            <div key={stat.name} className="bg-white rounded-lg shadow p-6">
              <div className="flex items-center gap-4">
                <div className={`${stat.color} p-3 rounded-lg`}>
                  <stat.icon className="w-6 h-6 text-white" />
                </div>
                <div>
                  <p className="text-gray-500 text-sm">{stat.name}</p>
                  <p className="text-2xl font-bold">{stat.value.toLocaleString()}</p>
                  {stat.change && (
                    <p className="text-xs text-green-600">{stat.change}</p>
                  )}
                </div>
              </div>
            </div>
          ))}
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mt-8">
        {/* Active Users Today */}
        <div className="bg-white rounded-lg shadow p-6">
          <div className="flex items-center gap-2 mb-4">
            <Activity className="w-5 h-5 text-blue-500" />
            <h2 className="text-lg font-semibold">Activity</h2>
          </div>
          <div className="flex items-center justify-between p-4 bg-blue-50 rounded-lg">
            <div>
              <p className="text-sm text-gray-600">Active users today</p>
              <p className="text-3xl font-bold text-blue-600">
                {stats?.active_users_today ?? 0}
              </p>
            </div>
            <Activity className="w-12 h-12 text-blue-200" />
          </div>
        </div>

        {/* New Users */}
        <div className="bg-white rounded-lg shadow p-6">
          <div className="flex items-center gap-2 mb-4">
            <UserPlus className="w-5 h-5 text-green-500" />
            <h2 className="text-lg font-semibold">Growth</h2>
          </div>
          <div className="flex items-center justify-between p-4 bg-green-50 rounded-lg">
            <div>
              <p className="text-sm text-gray-600">New users today</p>
              <p className="text-3xl font-bold text-green-600">
                {stats?.new_users_today ?? 0}
              </p>
            </div>
            <UserPlus className="w-12 h-12 text-green-200" />
          </div>
        </div>
      </div>

      <div className="mt-8 bg-white rounded-lg shadow p-6">
        <h2 className="text-lg font-semibold mb-4">Quick Actions</h2>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          <a
            href="/chains/new"
            className="flex items-center gap-3 p-4 border rounded-lg hover:bg-gray-50 transition-colors"
          >
            <div className="p-2 bg-purple-100 rounded-lg">
              <BookOpen className="w-5 h-5 text-purple-600" />
            </div>
            <div>
              <p className="font-medium">Create Chain</p>
              <p className="text-sm text-gray-500">Add a new lesson chain</p>
            </div>
          </a>
          
          <a
            href="/chains"
            className="flex items-center gap-3 p-4 border rounded-lg hover:bg-gray-50 transition-colors"
          >
            <div className="p-2 bg-blue-100 rounded-lg">
              <FileText className="w-5 h-5 text-blue-600" />
            </div>
            <div>
              <p className="font-medium">Manage Content</p>
              <p className="text-sm text-gray-500">Edit chains and lessons</p>
            </div>
          </a>
          
          <a
            href="/users"
            className="flex items-center gap-3 p-4 border rounded-lg hover:bg-gray-50 transition-colors"
          >
            <div className="p-2 bg-green-100 rounded-lg">
              <Users className="w-5 h-5 text-green-600" />
            </div>
            <div>
              <p className="font-medium">Manage Users</p>
              <p className="text-sm text-gray-500">View users and grant premium</p>
            </div>
          </a>
        </div>
      </div>
    </div>
  )
}
