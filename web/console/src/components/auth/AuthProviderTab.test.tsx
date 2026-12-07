import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, it, expect } from 'vitest'
import { AuthProviderTab } from './AuthProviderTab'
import type { AuthProvider } from '@/types/auth'

const oauth: AuthProvider = {
  id: 'p1', type: 'oauth', name: 'OIDC', status: 'connected', issuerUrl: 'http://localhost/issuer', clientId: 'client',
  clientSecret: '********', scopes: 'openid', redirectUri: 'http://localhost/cb', autoProvision: true, lastVerified: null, createdAt: null,
}
const ldap: AuthProvider = { id: 'p2', type: 'ldap', name: 'Directory', status: 'not_configured', serverUrl: 'ldap://localhost', lastVerified: null, createdAt: null }

describe('AuthProviderTab labels', () => {
  it('renders captions as plain text outside edit mode, Coming Soon included', () => {
    const { container } = render(<AuthProviderTab providers={[oauth, ldap]} />)
    expect(container.querySelectorAll('label')).toHaveLength(0)
    expect(screen.getByText('Issuer URL')).toBeInTheDocument()
    expect(screen.getByText('Server URL')).toBeInTheDocument()
  })

  it('ties each caption to its control in edit mode and names the switch', async () => {
    const user = userEvent.setup()
    const { container } = render(<AuthProviderTab providers={[oauth]} />)
    await user.click(screen.getByRole('button', { name: 'Edit Configuration' }))
    expect(screen.getByLabelText('Issuer URL')).toBeInTheDocument()
    expect(screen.getByLabelText('Client ID')).toBeInTheDocument()
    expect(screen.getByRole('switch', { name: 'Auto-Provision Users' })).toBeInTheDocument()
    for (const label of container.querySelectorAll('label')) expect(document.getElementById(label.htmlFor), label.textContent ?? '').not.toBeNull()
  })
})
