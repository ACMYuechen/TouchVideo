import { createContext } from 'react'

export const Auth = createContext<{
  token: string
  accessLost: (error: unknown) => boolean
}>({ token: '', accessLost: () => false })
