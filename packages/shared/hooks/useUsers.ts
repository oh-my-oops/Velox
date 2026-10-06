/**
 * User management hooks
 */

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../api'
import type { User } from '../types/auth'
import type { CreateUserRequest, UpdateUserRequest } from '../types/admin'

// --- Query Keys ---

export const userKeys = {
  all: ['users'] as const,
  list: () => [...userKeys.all, 'list'] as const,
  detail: (id: number) => [...userKeys.all, 'detail', id] as const,
  libraryAccess: (id: number) => [...userKeys.all, 'library-access', id] as const,
}

// --- Hooks ---

export function useUsers() {
  return useQuery({
    queryKey: userKeys.list(),
    queryFn: () => api.get<User[]>('/users'),
  })
}

export function useCreateUser() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: CreateUserRequest) => api.post<User>('/users', data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: userKeys.list() })
    },
  })
}

export function useUpdateUser() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, data }: { id: number; data: UpdateUserRequest }) =>
      api.patch<User>(`/users/${id}`, data),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: userKeys.list() })
      queryClient.invalidateQueries({ queryKey: userKeys.detail(variables.id) })
    },
  })
}

export function useDeleteUser() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => api.delete(`/users/${id}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: userKeys.list() })
    },
  })
}

export function useResetPassword() {
  return useMutation({
    // Sets a new password without the current one and signs the user out on
    // every device.
    mutationFn: ({ userId, password }: { userId: number; password: string }) =>
      api.put(`/users/${userId}/password`, { password }),
  })
}

export function useLibraryAccess(userId: number) {
  return useQuery({
    queryKey: userKeys.libraryAccess(userId),
    queryFn: () => api.get<{ library_ids: number[] }>(`/users/${userId}/library-access`),
  })
}

export function useSetLibraryAccess() {
  const queryClient = useQueryClient()
  return useMutation({
    // The endpoint replaces the user's whole access list, so pass every library
    // the user should keep — sending a single id revokes access to the rest.
    // There is no per-library access type on the server.
    mutationFn: ({ userId, libraryIds }: { userId: number; libraryIds: number[] }) =>
      api.put(`/users/${userId}/library-access`, { library_ids: libraryIds }),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: userKeys.libraryAccess(variables.userId) })
    },
  })
}
