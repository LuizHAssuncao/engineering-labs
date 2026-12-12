# Add an exercise

Read [AGENTS.md](../AGENTS.md) for the quality and privacy rules. Choose one decision or skill to practise, a realistic audience and a difficulty. Use past learning gaps only when the learner supplies them. Pick a different format or stack when it better fits the skill.

## Create and register

From the root, replace the sample ID with the next unused number and a neutral slug. Confirm the folder and number are free first.

```sh
id=002-project-name
mkdir "exercises/$id" && cp -R templates/exercise/. "exercises/$id/"
```

1. Fill the brief in the new folder. State the deliverable, constraints, expected observations and how to tell a good outcome from a shortcut. Remove unused sections. Choose the smallest useful set of tools.
2. Add all inputs, local code, checks and pinned dependencies there. Keep commands consistent where meaningful. For example, a design exercise can ship a traffic forecast, two stakeholder requirements, a memo template and a scoring rubric. It needs no running service.
3. Add one linked row in the [catalog](../README.md). Use the entire folder name as ID. Keep the title, metadata and prerequisites neutral. Use a new edition for revisions and preserve the old starting commit.
4. Keep instructor material in a separate private directory. Copy the starting files to an independent scratch location, build and test your reference there and save it privately. See [private pack](#private-pack) below.
5. Walk through the brief from a clean export of the learner files. Confirm setup works, the starting behavior matches the brief, the completed work passes and a plausible shortcut fails. Try stop, reset and repeat. Record hardware, data size, versions and measurements privately. For a paper exercise, score two sample responses and check that a different defensible design can pass.
6. Recheck public filenames, test output, Git changes and history. Verify old catalog links and leave unrelated labs alone. Deliver a clean starting state and instructions for finding the private pack. Report any untested part explicitly.

## Private pack

Keep `../engineering-labs-private/<id>/instructor/v1/` outside **every** learner checkout. Use a different private root if necessary. Back it up on storage the owner controls. Match the edition and include the starting revision or a checksum manifest. Use separate `HINT-1.md`, `HINT-2.md` and subsequent files, ordered from subtle to explicit. In `GUIDE.md` cover the underlying mechanisms, evidence, timeline where relevant, investigation or design method, reasonable false starts, alternatives, risks, production monitoring, prevention, reading, comprehension questions and scoring rubric. Supply a runnable reference change or worked exemplar, test instructions, real results and limitations. Keep original files, solutions, private records and archives separate.

## Reusable prompt

Copy this prompt and fill in the first line. An agent needs access to the repository and a private location outside it.

> Create the next Engineering Labs exercise. Focus on [skill or learner-provided gap], with [format or choose one], [difficulty] and [time budget]. Use [constraints or choose the simplest suitable stack].
>
> Read AGENTS.md, README.md, docs/authoring.md and templates/exercise/README.md first. Inspect existing IDs and preserve earlier labs and local edits. Implement the complete independent exercise, register it and provide the commands or rubric. Give the learner a realistic task, observable requirements and room for different sound solutions. Keep the answer out of learner files, history, branches, diffs, tool output, progress and handoff.
>
> Prepare progressive hints, a guide, a tested reference and supporting measurements in a durable private pack keyed by ID and edition outside the checkout. Test the entry state and completed work separately, reject plausible shortcuts, calibrate with real observations and repeat from a clean copy. Restore the starting state. Return only a spoiler-free handoff, validation summary, limitations and private access instructions. Work autonomously and state any genuine blocker.
