# AGENTS

## Memory allocation

- Design code so that hot paths (reading, writing, searching, parsing) do
  not allocate memory on the heap. The goal is to avoid extra work for the
  garbage collector.
- Reuse caller-provided buffers and preallocated slices; never return a newly
  allocated slice from a hot-path method.
- Do not build strings (`fmt.Sprintf`, `filepath.Join`, concatenation) or
  box values into interfaces on a hot path. `fmt.Errorf` is allowed only on
  error paths.
- Do not capture variables in closures created on a hot path.
- Keep long-lived resources (open files, mmap regions) open instead of
  reopening them per call.
- Allocation is acceptable only in rare, amortized operations (open, create,
  file rotation) and must be documented.
- Verify with `go build -gcflags=-m` (escape analysis) and cover each hot
  path with a `testing.AllocsPerRun` test that requires zero allocations.

## Code style

- Name the method receiver `self` in every type, for uniformity.
