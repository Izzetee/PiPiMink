import js from '@eslint/js'
import reactHooks from 'eslint-plugin-react-hooks'
import tseslint from 'typescript-eslint'

export default tseslint.config(
  { ignores: ['dist', 'node_modules'] },
  js.configs.recommended,
  tseslint.configs.recommended,
  reactHooks.configs.flat.recommended,
  {
    rules: {
      // 10 existing mount-time data loaders call setState from an effect; refactoring them to a data layer is a follow-up (backlog in the ci-hardening design).
      'react-hooks/set-state-in-effect': 'off',
    },
  },
)
