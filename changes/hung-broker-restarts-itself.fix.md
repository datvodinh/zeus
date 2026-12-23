### Broker

- A broker that hangs starts itself again. It looks at itself every 10 seconds, and after a minute with something
  every request needs missing it writes what it was stuck on to its log and starts over; apps and computers connect
  again by themselves. The new setting `BROKER_STUCK_AFTER` changes the minute, and `0` turns it off.
- The container's health check ends a broker that takes connections and answers none for a minute, so Docker starts it
  again. A broker run by systemd can use its watchdog for the same (Run a broker, A stuck broker).
