# Code ownership

Use the surrounding code and its callers to find the right owner for a rule.

- For a fix with a clear owner, start with that module and its tests.
- Before adding behavior or a file, consult the nearest relevant package or
  architecture guide. If there is no guide, search for similar behavior.
  Inspect the closest implementation and its tests when they exist. Stop when
  the owner and dependency direction are clear.
- If several modules look plausible, inspect their responsibilities and a
  representative caller. Place each decision with the state or rule it
  governs. Introduce a group when a distinct responsibility needs an owner.
- If code and guidance disagree, determine whether the guide expresses an
  intended constraint or describes an obsolete layout before choosing a home.

During implementation, record recurring placement ambiguities in the nearest
appropriate guide. Update that guide in the same change when ownership or a
documented entry point moves. Describe what each area owns and where
cross-component tests belong. Use source search for file and symbol inventories.

During review, report a placement or guidance discrepancy when it affects the
requested work. Explain which responsibility or dependency supports the finding.
