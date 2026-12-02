# Preface

This knowledge base file is intended to instruct AI agents about updating SKILLS, AGENTS, and specifically the RULESET when changes are made to the repository that affect these components.

# Laws

When modelctl cli code is changed, SKILLS, AGENTS and RULESET should be checked and updated accordingly to reflect the changes in the repository.
When an update is made on anything inside this directory the changelog in this file should be updated to reflect the modifications. A very concise and clear description of the change is expected.

# Concepts

Following there are the key concepts and guidelines for updating agents, skills, and the RULESET when changes occur in the repository.

## Agents

Agents are meant to work in pipeline. Each agent should be designed to handle a specific stage of the pipeline and interact with other agents with clear input/ouptut interfaces.
Each agent should be instructed with at least one skill that it can utilize to perform its designated tasks within the pipeline.

## Skills

Skills define the capabilities that agents can leverage to perform their tasks. When changes are made to the repository that affect the functionality or requirements of skills, the corresponding skill definitions should be updated accordingly.

## RULESET

The RULESET outlines the rules and guidelines that govern the behavior of agents and skills. Any modifications to the repository that impact these rules should be reflected in the RULESET to ensure consistent and correct operation of the pipeline.

## Changelog

- **2026-12-02** - Creation
