### Broker

- The remote desktop's media process finds its public address from the broker's name, and looks it up again each
  minute, so a broker whose address changes keeps its remote desktop with no new setting and no restart.
  `MEDIA_PUBLIC_HOST` names another host name, and `MEDIA_PUBLIC_IP` still fixes the address.
- `mise run configure` no longer writes `MEDIA_PUBLIC_IP`, and empties one it wrote before while the name still
  gives that address. `mise run doctor` says when a fixed `MEDIA_PUBLIC_IP` is not where the name points.
