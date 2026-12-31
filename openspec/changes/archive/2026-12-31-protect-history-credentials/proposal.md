## Why
A Git settings probe inherits signing credentials and invalid key references can reach diagnostics (#160).
## What Changes
Restrict child environments and accept only named signing references. Define the credential boundary for future shared providers.
## Impact
Local signing, Git settings discovery and Windows cleanup. No remote service or new secret store.
