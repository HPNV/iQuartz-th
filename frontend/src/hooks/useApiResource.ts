import { useCallback, useEffect, useState } from 'react'

import { ApiError } from '../api/client'

export type LoadStatus = 'loading' | 'error' | 'ready'

export type ApiResource<T> = {
  data: T
  status: LoadStatus
  errorMessage: string
  reload: () => void
}

type SettledResult<T> = {
  requestKey: string
  data: T
  errorMessage: string
}

export function useApiResource<T>(
  loader: (signal: AbortSignal) => Promise<T>,
  initialValue: T,
  fallbackMessage: string,
  key = '',
): ApiResource<T> {
  const [reloadKey, setReloadKey] = useState(0)
  const [result, setResult] = useState<SettledResult<T> | null>(null)
  const requestKey = `${key}#${reloadKey}`

  useEffect(() => {
    const controller = new AbortController()
    let active = true

    loader(controller.signal)
      .then((value) => {
        if (active) {
          setResult({ requestKey, data: value, errorMessage: '' })
        }
      })
      .catch((error: unknown) => {
        if (active) {
          const errorMessage = error instanceof ApiError ? error.message : fallbackMessage
          setResult({ requestKey, data: initialValue, errorMessage })
        }
      })

    return () => {
      active = false
      controller.abort()
    }
  }, [loader, requestKey, fallbackMessage, initialValue])

  const reload = useCallback(() => {
    setReloadKey((current) => current + 1)
  }, [])

  let status: LoadStatus = 'loading'
  let data = initialValue
  let errorMessage = ''

  if (result !== null && result.requestKey === requestKey) {
    data = result.data
    errorMessage = result.errorMessage
    status = errorMessage === '' ? 'ready' : 'error'
  }

  return { data, status, errorMessage, reload }
}
