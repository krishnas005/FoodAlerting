import { useCallback, useEffect, useRef, useState } from 'react'
import { errorMessage } from '../services/client'

export function useAsync<T>(load: () => Promise<T>) {
  const [data, setData] = useState<T>()
  const [error, setError] = useState<string>()
  const [loading, setLoading] = useState(true)
  const latest = useRef(0)

  const reload = useCallback(async () => {
    const request = ++latest.current
    setLoading(true)
    try {
      const result = await load()
      // drop stale responses
      if (request !== latest.current) return
      setData(result)
      setError(undefined)
    } catch (caught) {
      if (request === latest.current) setError(errorMessage(caught))
    } finally {
      if (request === latest.current) setLoading(false)
    }
  }, [load])

  useEffect(() => {
    void reload()
  }, [reload])

  return { data, error, loading, reload }
}
