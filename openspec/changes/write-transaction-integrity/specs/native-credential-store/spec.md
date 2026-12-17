## ADDED Requirements

### Requirement: A Keychain replacement proves the retained item readable

Before AIGW modifies a retained Keychain item, it SHALL read that item's own
value and SHALL refuse the modification when the value cannot be read. An item
that another writer replaced since the lookup SHALL be looked up again rather
than modified through the replaced reference.

#### Scenario: Another writer replaced the item before the modification

- **WHEN** another writer replaces a slot's Keychain item between AIGW's lookup
  and its modification
- **THEN** the modification SHALL fail on the replaced item and AIGW SHALL look
  the slot up again
- **AND** the slot SHALL end holding AIGW's value, or the other writer's when the
  lookups are exhausted.

#### Scenario: The retained item cannot be read

- **WHEN** the retained Keychain item's value cannot be read by this identity
- **THEN** AIGW SHALL NOT modify the item and SHALL report the Keychain status.
