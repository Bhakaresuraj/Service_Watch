import { useCallback, useEffect, useState } from 'react'

// Loads data from the API now, and again every `seconds` seconds,
// so the dashboard always shows fresh results without a page refresh.
export default function usePolling(loader, seconds = 10) {
  const [data, setData] = useState(null)
  const [error, setError] = useState('')

  const reload = useCallback(async () => {
    try {
      setData(await loader())
      setError('')
    } catch (err) {
      setError(err.message)
    }
  }, [loader])

  useEffect(() => {
    // The first load and every refresh happen inside callbacks,
    // never directly in the effect body.
    const first = setTimeout(reload, 0)
    const timer = setInterval(reload, seconds * 1000)
    return () => {
      clearTimeout(first)
      clearInterval(timer)
    }
  }, [reload, seconds])

  return { data, error, reload }
}
