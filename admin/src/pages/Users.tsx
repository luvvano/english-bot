import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Users as UsersIcon, Crown, X } from 'lucide-react'
import { usersApi, User } from '../api/client'
import SearchInput from '../components/SearchInput'
import Pagination from '../components/Pagination'
import Badge from '../components/Badge'
import Modal from '../components/Modal'

export default function Users() {
  const queryClient = useQueryClient()
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const [selectedUser, setSelectedUser] = useState<User | null>(null)
  const [premiumDays, setPremiumDays] = useState(30)
  const [isGrantModalOpen, setIsGrantModalOpen] = useState(false)
  
  const perPage = 20

  const { data, isLoading } = useQuery({
    queryKey: ['users', page, search],
    queryFn: () => usersApi.list({ page, per_page: perPage, search: search || undefined }).then(res => res.data),
  })

  const { data: userProgress } = useQuery({
    queryKey: ['user-progress', selectedUser?.id],
    queryFn: () => usersApi.getProgress(selectedUser!.id).then(res => res.data),
    enabled: !!selectedUser,
  })

  const grantPremiumMutation = useMutation({
    mutationFn: ({ userId, days }: { userId: number; days: number }) =>
      usersApi.grantPremium(userId, days),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
      if (selectedUser) {
        queryClient.invalidateQueries({ queryKey: ['user', selectedUser.id] })
      }
      setIsGrantModalOpen(false)
    },
  })

  const revokePremiumMutation = useMutation({
    mutationFn: (userId: number) => usersApi.revokePremium(userId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
      if (selectedUser) {
        queryClient.invalidateQueries({ queryKey: ['user', selectedUser.id] })
      }
    },
  })

  const handleSearchChange = (value: string) => {
    setSearch(value)
    setPage(1)
  }

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
    })
  }

  const formatDateTime = (dateString: string) => {
    return new Date(dateString).toLocaleString('en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    })
  }

  const getUserDisplayName = (user: User) => {
    if (user.first_name || user.last_name) {
      return [user.first_name, user.last_name].filter(Boolean).join(' ')
    }
    if (user.username) {
      return `@${user.username}`
    }
    return `User ${user.telegram_id}`
  }

  return (
    <div>
      <div className="flex justify-between items-center mb-8">
        <h1 className="text-2xl font-bold">Users</h1>
      </div>

      <div className="flex gap-4 mb-6">
        <SearchInput
          value={search}
          onChange={handleSearchChange}
          placeholder="Search by Telegram ID or username..."
          className="w-96"
        />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Users List */}
        <div className="lg:col-span-2">
          <div className="bg-white rounded-lg shadow overflow-hidden">
            {isLoading ? (
              <div className="p-8 text-center text-gray-500">Loading...</div>
            ) : !data || data.items.length === 0 ? (
              <div className="p-8 text-center text-gray-500">
                <UsersIcon className="w-12 h-12 mx-auto mb-2 text-gray-300" />
                <p>{search ? 'No users match your search' : 'No users yet'}</p>
              </div>
            ) : (
              <>
                <table className="w-full">
                  <thead className="bg-gray-50 border-b">
                    <tr>
                      <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                        User
                      </th>
                      <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                        Status
                      </th>
                      <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                        Joined
                      </th>
                      <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                        Last Active
                      </th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-gray-200">
                    {data.items.map((user) => (
                      <tr
                        key={user.id}
                        onClick={() => setSelectedUser(user)}
                        className={`hover:bg-gray-50 cursor-pointer ${
                          selectedUser?.id === user.id ? 'bg-blue-50' : ''
                        }`}
                      >
                        <td className="px-6 py-4">
                          <div className="flex items-center gap-3">
                            <div className="w-10 h-10 rounded-full bg-gray-200 flex items-center justify-center">
                              <UsersIcon className="w-5 h-5 text-gray-500" />
                            </div>
                            <div>
                              <div className="font-medium flex items-center gap-2">
                                {getUserDisplayName(user)}
                                {user.is_premium && (
                                  <Crown className="w-4 h-4 text-yellow-500" />
                                )}
                              </div>
                              <div className="text-sm text-gray-500">
                                {user.username && `@${user.username} • `}
                                ID: {user.telegram_id}
                              </div>
                            </div>
                          </div>
                        </td>
                        <td className="px-6 py-4">
                          {user.is_premium ? (
                            <Badge variant="warning">
                              <Crown className="w-3 h-3 mr-1" />
                              Premium
                            </Badge>
                          ) : (
                            <Badge>Free</Badge>
                          )}
                        </td>
                        <td className="px-6 py-4 text-sm text-gray-500">
                          {formatDate(user.created_at)}
                        </td>
                        <td className="px-6 py-4 text-sm text-gray-500">
                          {formatDate(user.last_active_at)}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>

                {data.total_pages > 1 && (
                  <div className="p-4 border-t">
                    <Pagination
                      page={page}
                      totalPages={data.total_pages}
                      onPageChange={setPage}
                    />
                  </div>
                )}
              </>
            )}
          </div>
        </div>

        {/* User Details Sidebar */}
        <div className="lg:col-span-1">
          {selectedUser ? (
            <div className="bg-white rounded-lg shadow sticky top-4">
              <div className="p-6 border-b">
                <div className="flex items-center justify-between mb-4">
                  <h2 className="text-lg font-semibold">User Details</h2>
                  <button
                    onClick={() => setSelectedUser(null)}
                    className="text-gray-400 hover:text-gray-600"
                  >
                    <X className="w-5 h-5" />
                  </button>
                </div>

                <div className="flex items-center gap-3 mb-4">
                  <div className="w-12 h-12 rounded-full bg-gray-200 flex items-center justify-center">
                    <UsersIcon className="w-6 h-6 text-gray-500" />
                  </div>
                  <div>
                    <div className="font-medium">{getUserDisplayName(selectedUser)}</div>
                    {selectedUser.username && (
                      <div className="text-sm text-gray-500">@{selectedUser.username}</div>
                    )}
                  </div>
                </div>

                <dl className="space-y-2 text-sm">
                  <div className="flex justify-between">
                    <dt className="text-gray-500">Telegram ID</dt>
                    <dd className="font-mono">{selectedUser.telegram_id}</dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-gray-500">Language</dt>
                    <dd>{selectedUser.language_code || 'Not set'}</dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-gray-500">Joined</dt>
                    <dd>{formatDateTime(selectedUser.created_at)}</dd>
                  </div>
                  <div className="flex justify-between">
                    <dt className="text-gray-500">Last Active</dt>
                    <dd>{formatDateTime(selectedUser.last_active_at)}</dd>
                  </div>
                </dl>
              </div>

              {/* Premium Section */}
              <div className="p-6 border-b">
                <h3 className="font-medium mb-3 flex items-center gap-2">
                  <Crown className="w-4 h-4 text-yellow-500" />
                  Premium Status
                </h3>

                {selectedUser.is_premium ? (
                  <div className="space-y-3">
                    <div className="flex items-center justify-between text-sm">
                      <span className="text-gray-500">Expires</span>
                      <span className="text-green-600">
                        {selectedUser.premium_until
                          ? formatDate(selectedUser.premium_until)
                          : 'Never'}
                      </span>
                    </div>
                    <div className="flex gap-2">
                      <button
                        onClick={() => setIsGrantModalOpen(true)}
                        className="flex-1 px-3 py-2 text-sm bg-yellow-100 text-yellow-700 rounded-md hover:bg-yellow-200"
                      >
                        Extend
                      </button>
                      <button
                        onClick={() => revokePremiumMutation.mutate(selectedUser.id)}
                        disabled={revokePremiumMutation.isPending}
                        className="flex-1 px-3 py-2 text-sm bg-red-100 text-red-700 rounded-md hover:bg-red-200 disabled:opacity-50"
                      >
                        {revokePremiumMutation.isPending ? 'Revoking...' : 'Revoke'}
                      </button>
                    </div>
                  </div>
                ) : (
                  <button
                    onClick={() => setIsGrantModalOpen(true)}
                    className="w-full px-3 py-2 text-sm bg-yellow-500 text-white rounded-md hover:bg-yellow-600"
                  >
                    Grant Premium
                  </button>
                )}
              </div>

              {/* Progress Section */}
              <div className="p-6">
                <h3 className="font-medium mb-3">Learning Progress</h3>

                {userProgress && userProgress.length > 0 ? (
                  <div className="space-y-3">
                    {userProgress.map((progress) => (
                      <div key={progress.chain_id} className="p-3 bg-gray-50 rounded-lg">
                        <div className="font-medium text-sm mb-1">{progress.chain_title}</div>
                        <div className="flex justify-between text-xs text-gray-500">
                          <span>Lessons: {progress.lessons_completed}/{progress.lessons_total}</span>
                          <span>Tests: {progress.tests_passed}/{progress.tests_total}</span>
                        </div>
                        <div className="mt-2 h-2 bg-gray-200 rounded-full overflow-hidden">
                          <div
                            className="h-full bg-blue-500 rounded-full"
                            style={{
                              width: `${(progress.lessons_completed / progress.lessons_total) * 100}%`,
                            }}
                          />
                        </div>
                      </div>
                    ))}
                  </div>
                ) : (
                  <p className="text-sm text-gray-500">No progress yet</p>
                )}
              </div>
            </div>
          ) : (
            <div className="bg-white rounded-lg shadow p-8 text-center text-gray-500">
              <UsersIcon className="w-12 h-12 mx-auto mb-2 text-gray-300" />
              <p>Select a user to view details</p>
            </div>
          )}
        </div>
      </div>

      {/* Grant Premium Modal */}
      <Modal
        isOpen={isGrantModalOpen}
        onClose={() => setIsGrantModalOpen(false)}
        title="Grant Premium Access"
        size="sm"
      >
        <div className="space-y-4">
          <p className="text-sm text-gray-600">
            Grant premium access to <strong>{selectedUser && getUserDisplayName(selectedUser)}</strong>
          </p>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Duration (days)
            </label>
            <div className="flex gap-2">
              {[7, 30, 90, 365].map((days) => (
                <button
                  key={days}
                  type="button"
                  onClick={() => setPremiumDays(days)}
                  className={`px-3 py-1 text-sm rounded-md border ${
                    premiumDays === days
                      ? 'border-blue-500 bg-blue-50 text-blue-700'
                      : 'border-gray-300 hover:bg-gray-50'
                  }`}
                >
                  {days}d
                </button>
              ))}
            </div>
            <input
              type="number"
              min="1"
              value={premiumDays}
              onChange={(e) => setPremiumDays(parseInt(e.target.value) || 30)}
              className="mt-2 w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>

          <div className="flex justify-end gap-3">
            <button
              onClick={() => setIsGrantModalOpen(false)}
              className="px-4 py-2 text-gray-700 bg-gray-100 rounded-md hover:bg-gray-200"
            >
              Cancel
            </button>
            <button
              onClick={() =>
                selectedUser &&
                grantPremiumMutation.mutate({ userId: selectedUser.id, days: premiumDays })
              }
              disabled={grantPremiumMutation.isPending}
              className="px-4 py-2 bg-yellow-500 text-white rounded-md hover:bg-yellow-600 disabled:opacity-50"
            >
              {grantPremiumMutation.isPending ? 'Granting...' : 'Grant Premium'}
            </button>
          </div>
        </div>
      </Modal>
    </div>
  )
}
