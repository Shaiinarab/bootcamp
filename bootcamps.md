# Bootcamps

## Overview

Dedicated pages for each bootcamp running on the system. Each bootcamp has its own theme and configuration.

## Bootcamp List

- [Bootcamp 1](#bootcamp-1) - Theme: Solarized Dark
- [Bootcamp 2](#bootcamp-2) - Theme: Nord
- [Bootcamp 3](#bootcamp-3) - Theme: Dracula

## Individual Bootcamp Pages

- [Bootcamp 1](bootcamp-1/index.md) - Solarized Dark theme
- [Bootcamp 2](bootcamp-2/index.md) - Nord theme
- [Bootcamp 3](bootcamp-3/index.md) - Dracula theme

## Adding a New Bootcamp

To add a new bootcamp:

1. Create a new directory under `bootcamp/` (e.g., `bootcamp-new/`)
2. Add a theme configuration file (`theme.conf`)
3. Create `index.md` with bootcamp details
4. Update this `bootcamps.md` to include the new entry

## Sace-hub Integration

This bootcamp system integrates with `/Uni/association/sace-hub` as documented in `freebuff.md`. The sace-hub contains:

- `bootcamps.json` - Machine-readable bootcamp state
- `README.md` - Integration documentation

### Workflow

1. Update bootcamp configurations in sace-hub
2. Reflect changes in `bootcamps.md`
3. Ensure all bootcamp entries are consistent across both locations

## Theme System

Each bootcamp supports a theme that can be changed based on the week's running schedule. Theme files are stored in each bootcamp's directory (`theme.conf`).

### Theme Changes Per Week

Themes can be swapped weekly based on the bootcamp running schedule. Example workflow:

1. Check which bootcamp is running this week
2. Update the theme configuration file accordingly
3. Reflect the change in the bootcamp's `index.md`
