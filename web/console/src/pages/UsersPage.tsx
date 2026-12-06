import { useState, useEffect, useCallback, useReducer } from 'react'
import { Users, Loader2, AlertCircle } from 'lucide-react'
import { AuthAndUsers } from '@/components/auth'
import {
  fetchAuthProviders,
  saveAuthProvider,
  testAuthProvider,
  fetchUsers,
  addLocalUser,
  changeUserRole,
  deleteUser,
  fetchGroups,
  changeGroupRole,
  addRoutingRule,
  removeRoutingRule,
  fetchAuditLog,
} from '@/api/auth'
import type { AuthProvider, User, Group, AuditEntry, UserRole, RoutingRule } from '@/types/auth'

export function UsersPage() {
  const [providers, setProviders] = useState<AuthProvider[]>([])
  const [users, setUsers] = useState<User[]>([])
  const [groups, setGroups] = useState<Group[]>([])
  const [auditLog, setAuditLog] = useState<AuditEntry[]>([])
  const [isLoading, setIsLoading] = useState(true)
  // The counter keys the alert, so a repeated message is a new element and is announced again.
  const [{ text: error, count: errorCount }, setError] = useReducer(
    (state: { text: string | null; count: number }, text: string | null) => ({ text, count: state.count + 1 }),
    { text: null, count: 0 },
  )

  const loadData = useCallback(async () => {
    try {
      const [p, u, g, a] = await Promise.all([
        fetchAuthProviders(),
        fetchUsers(),
        fetchGroups(),
        fetchAuditLog(),
      ])
      setProviders(p)
      setUsers(u)
      setGroups(g)
      setAuditLog(a)
      setError(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load auth data')
    } finally {
      setIsLoading(false)
    }
  }, [])

  useEffect(() => { loadData() }, [loadData])

  const handleSaveProvider = useCallback(async (provider: AuthProvider) => {
    try {
      await saveAuthProvider(provider)
      await loadData()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save provider')
    }
  }, [loadData])

  const handleTestProvider = useCallback(async (providerId: string) => {
    try {
      await testAuthProvider(providerId)
      await loadData()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to test provider')
    }
  }, [loadData])

  const handleChangeUserRole = useCallback(async (userId: string, role: UserRole) => {
    try {
      await changeUserRole(userId, role)
      await loadData()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to change user role')
    }
  }, [loadData])

  const handleDeleteUser = useCallback(async (userId: string, reason: string) => {
    try {
      await deleteUser(userId, reason)
      await loadData()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete user')
    }
  }, [loadData])

  const handleAddLocalUser = useCallback(async (name: string, email: string, role: UserRole) => {
    try {
      await addLocalUser(name, email, role)
      await loadData()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to add local user')
    }
  }, [loadData])

  const handleChangeGroupRole = useCallback(async (groupId: string, role: UserRole) => {
    try {
      await changeGroupRole(groupId, role)
      await loadData()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to change group role')
    }
  }, [loadData])

  const handleAddRoutingRule = useCallback(async (groupId: string, rule: Omit<RoutingRule, 'id'>) => {
    try {
      await addRoutingRule(groupId, rule)
      await loadData()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to add routing rule')
    }
  }, [loadData])

  const handleRemoveRoutingRule = useCallback(async (groupId: string, ruleId: string) => {
    try {
      await removeRoutingRule(groupId, ruleId)
      await loadData()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to remove routing rule')
    }
  }, [loadData])

  if (isLoading) {
    return (
      <div role="status" className="flex items-center justify-center h-64">
        <Loader2 className="w-6 h-6 text-indigo-600 dark:text-indigo-400 animate-spin" />
        <span className="sr-only">Loading</span>
      </div>
    )
  }

  return (
    <div className="p-6">
      <div className="flex items-center gap-3 mb-4">
        <Users className="w-6 h-6 text-indigo-600 dark:text-indigo-400" strokeWidth={1.75} />
        <h1 className="text-2xl font-semibold text-slate-900 dark:text-slate-100">Users</h1>
      </div>
      {error && (
        <div key={errorCount} role="alert" className="mb-4 rounded-xl border border-red-200 bg-red-50/60 dark:border-red-500/20 dark:bg-red-950/30 px-4 py-3">
          <div className="flex items-center gap-2">
            <AlertCircle className="w-4 h-4 text-red-700 dark:text-red-400 shrink-0" strokeWidth={1.75} aria-hidden="true" />
            <p className="text-sm text-red-700 dark:text-red-300">{error}</p>
            <button
              onClick={() => {
                setError(null)
                document.querySelector<HTMLElement>('main')?.focus()
              }}
              className="ml-auto text-xs text-red-700 hover:text-red-800 dark:text-red-400 dark:hover:text-red-300"
            >
              Dismiss
            </button>
          </div>
        </div>
      )}
      <AuthAndUsers
        authProviders={providers}
        users={users}
        groups={groups}
        auditLog={auditLog}
        onSaveProvider={handleSaveProvider}
        onTestProvider={handleTestProvider}
        onChangeUserRole={handleChangeUserRole}
        onDeleteUser={handleDeleteUser}
        onAddLocalUser={handleAddLocalUser}
        onChangeGroupRole={handleChangeGroupRole}
        onAddRoutingRule={handleAddRoutingRule}
        onRemoveRoutingRule={handleRemoveRoutingRule}
      />
    </div>
  )
}
