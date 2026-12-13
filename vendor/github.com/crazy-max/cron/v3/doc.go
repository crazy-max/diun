// Package cron schedules Go functions and jobs using cron expressions or fixed intervals.
//
// Create a scheduler with [New] and register a function with [Cron.AddFunc]
// or a [Job] with [Cron.AddJob]. Both return an [EntryID] for inspecting or
// removing the job and an error if the schedule cannot be parsed.
// To calculate the next activation without running a scheduler, use
// [ParseStandard] and call Next on the returned [Schedule].
//
// # Running jobs
//
// [Cron.Start] starts the scheduler in a goroutine. To run a stopped scheduler
// on the calling goroutine, use [Cron.Run]. Jobs run in their own goroutines.
// While the scheduler is running, callers can add jobs, inspect [Cron.Entries],
// or remove a job by ID.
//
// [Cron.Stop] stops future dispatches. Jobs already started continue running.
// Wait on the returned context to let those jobs finish during shutdown:
//
//	<-c.Stop().Done()
//
// # Schedule expressions
//
// The default parser accepts five space-separated fields in this order:
//
//	minute        0-59
//	hour          0-23
//	day of month  1-31
//	month         1-12 or JAN-DEC
//	day of week   0-7 (Sunday is 0 or 7) or SUN-SAT
//
// Names are case-insensitive. An asterisk (*) matches every value in a field.
// Use commas for lists (MON,WED,FRI), hyphens for inclusive ranges (9-17),
// and a slash for steps (*/15 in the minute field selects 0, 15, 30, and 45).
// A step starting at a single value runs to the end of the field: 5/15 selects
// minutes 5, 20, 35, and 50. A question mark (?) is an alias for * in either
// day field. For example, "0 9 1 * MON" runs at 09:00 on the first of each
// month and on every Monday.
// Weekday steps starting at 0 through 6 have an implicit end of Saturday (6):
// 1/2 selects Monday, Wednesday, and Friday. Writing 1-7/2 also selects Sunday.
// A step starting at 7 selects only Sunday.
//
// [WithSeconds] adds a required seconds field before the minute. Use
// [WithParser] and [NewParser] for other layouts, including optional seconds.
//
// The default parser also accepts these calendar schedules:
//
//	@yearly, @annually   January 1 at midnight
//	@monthly             the first of each month at midnight
//	@weekly              Sunday at midnight
//	@daily, @midnight    every day at midnight
//	@hourly              the start of every hour
//
// Use "@every 1h30m" for an interval measured from scheduler startup or
// registration on a running scheduler. The interval uses [time.ParseDuration]
// syntax and the one-second resolution of [Every]. Job runtime does not
// affect the interval. [Cron.ScheduleWithJitter] describes how a random delay
// affects subsequent runs.
//
// # Time zones
//
// Schedules default to [time.Local]. Set the scheduler's default with
// [WithLocation], or prefix one expression with a zone name. For example,
// "CRON_TZ=Asia/Tokyo 0 6 * * *" runs at 06:00 Tokyo time regardless of the
// scheduler's location. The legacy "TZ=" prefix is also accepted.
// When a zone's UTC offset changes, a skipped local time has no activation
// and a repeated local time can match twice.
//
// If the system clock is set back, a job can wait until the clock reaches
// its previously scheduled time. For example, if a per-minute job is due at
// 17:01 and the clock is set back to 15:01, the job can wait two hours
// for 17:01 to arrive.
//
// # Overlapping runs, panics, and logging
//
// By default, a new invocation can start while the previous one is still
// running. Use [SkipIfStillRunning] to drop overlapping invocations or
// [DelayIfStillRunning] to run them serially. Panic recovery is opt-in.
// Apply wrappers to every job with [WithChain], or to one job with [Chain.Then].
//
//	c := cron.New(cron.WithChain(
//		cron.Recover(cron.DefaultLogger),
//		cron.SkipIfStillRunning(cron.DefaultLogger),
//	))
//
// [WithLogger] sets the scheduler's logger. The default logger reports
// errors. Use [VerbosePrintfLogger] to include scheduling and execution events.
package cron
