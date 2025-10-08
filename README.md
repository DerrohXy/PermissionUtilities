# Basic implementation of a composite permission system

The permission framework runs on a basis built on the components:
- **Base**. This is a user defined base/scope for which a permission entry applies. For instance organization or group identifier.
- **Action**. The user action defined by the permission. Asterisk "*" implies all actions
- **Resource type**. Defines the kind/category of resource being referred to.
- **Resource id**. Identifies the exact resource a permission is tied to.

All aspects allow a global "*" setting which basically means "all".

The permission elements will have to be user defined. The utility provides the encasing skeleton for implementing permissions.