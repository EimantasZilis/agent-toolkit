# Directory layout

Use this procedure to evaluate a directory or package reorganization against
its responsibilities, dependencies, and tests.

1. Survey the full requested tree, including tests and fixtures. Look for
   distinct responsibilities crowded together and related behavior scattered
   across directories.
2. Sketch or inspect the destination tree. Identify what the parent and each
   child own and who calls them. Follow one representative behavior through
   the layout to check that its code and tests are easy to find.
3. Check the boundaries against actual dependencies and language rules. When
   many operations share a model, inspect which fields each reads or changes.
   Keep related state and decisions together. Place stateless work with its
   inputs and use nesting for responsibilities private to their parent.
4. Place component tests with their owner under project conventions. Group
   tests that cross owners by the behavior they exercise. Account for their
   fixtures, shared setup, and path references.
5. Reassess each affected directory against the original request. Check
   whether the change separates responsibilities even when individual files
   get shorter. Keep cohesive groups together when splitting would introduce
   cycles, forwarding layers, or wider access just for tests.

In implementation, move files in dependency order and verify behavior through
existing entry points. In review, describe the relevant boundary and cite the
evidence for any correction.
