# Spec Delta: console-accessibility

## ADDED Requirements

### Requirement: Token palette classes are scanned for contrast

The Design OS contrast scan SHALL resolve colour classes of the `primary`, `secondary` and `brand` palettes (for example
`text-brand-600`, `bg-primary-50`) to the Tailwind palette that `product/design-system/colors.json` names for them, and
SHALL check them like stock palette classes, so no colour class of these palettes is skipped.

#### Scenario: Low brand step fails

- **WHEN** the scan runs on the fixture `<span className="text-brand-300">Text</span>` with the approved brand palette
- **THEN** it fails for the light theme, naming the file, the class `text-brand-300` and the ratio
  (`web/console/src/design-os.test.ts`)

#### Scenario: Resolved like its palette

- **WHEN** the scan runs on `text-brand-<n>` and on the class of the named palette at the same step `<n>`
- **THEN** both report the same ratio
