---
name: csharp-testing
description: C#/.NET rules on top of testing — framework, table tests, test class names. Load before writing or reviewing C# tests.
---

# C# Testing Skill

Load `testing` first.

- Use the framework the test project's `*.csproj` references, and never two in one test project.
- Name a test class `{ClassUnderTest}Tests`.
- Write cases that share setup and check as one table test:
  `[Theory]` in xUnit, `[TestCase]` in NUnit, `[DataRow]` in MSTest.
