# Amazon CloudWatch Construct Library

## Metric objects

Metric objects represent a metric that is emitted by AWS services or your own
application, such as `CPUUsage`, `FailureCount` or `Bandwidth`.

Metric objects can be constructed directly or are exposed by resources as
attributes. Resources that expose metrics will have functions that look
like `metricXxx()` which will return a Metric object, initialized with defaults
that make sense.

For example, `lambda.Function` objects have the `fn.metricErrors()` method, which
represents the amount of errors reported by that Lambda function:

```go
var fn Function


errors := fn.metricErrors()
```

`Metric` objects can be account and region aware. You can specify `account` and `region` as properties of the metric, or use the `metric.attachTo(Construct)` method. `metric.attachTo()` will automatically copy the `region` and `account` fields of the `Construct`, which can come from anywhere in the Construct tree.

You can also instantiate `Metric` objects to reference any
[published metric](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/aws-services-cloudwatch-metrics.html)
that's not exposed using a convenience method on the CDK construct.
For example:

```go
hostedZone := route53.NewHostedZone(this, jsii.String("MyHostedZone"), &HostedZoneProps{
	ZoneName: jsii.String("example.org"),
})
metric := cloudwatch.NewMetric(&MetricProps{
	Namespace: jsii.String("AWS/Route53"),
	MetricName: jsii.String("DNSQueries"),
	DimensionsMap: map[string]*string{
		"HostedZoneId": hostedZone.hostedZoneId,
	},
})
```

### Instantiating a new Metric object

If you want to reference a metric that is not yet exposed by an existing construct,
you can instantiate a `Metric` object to represent it. For example:

```go
metric := cloudwatch.NewMetric(&MetricProps{
	Namespace: jsii.String("MyNamespace"),
	MetricName: jsii.String("MyMetric"),
	DimensionsMap: map[string]*string{
		"ProcessingStep": jsii.String("Download"),
	},
})
```

### Metric ID

Metrics can be assigned a unique identifier using the `id` property. This is
useful when referencing metrics in math expressions:

```go
metric := cloudwatch.NewMetric(&MetricProps{
	Namespace: jsii.String("AWS/Lambda"),
	MetricName: jsii.String("Invocations"),
	DimensionsMap: map[string]*string{
		"FunctionName": jsii.String("MyFunction"),
	},
	Id: jsii.String("invocations"),
})
```

The `id` must start with a lowercase letter and can only contain letters, numbers, and underscores.

### Metric Visible

Metrics can be hidden from dashboard graphs using the `visible` property:

```go
var fn Function


metric := fn.metricErrors(&MetricOptions{
	Visible: jsii.Boolean(false),
})
```

By default, all metrics are visible (`visible: true`). Setting `visible: false`
hides the metric from dashboard visualizations while still allowing it to be
used in math expressions given that it has an `id` set to it.

### Metric Math

Math expressions are supported by instantiating the `MathExpression` class.
For example, a math expression that sums two other metrics looks like this:

```go
var fn Function


allProblems := cloudwatch.NewMathExpression(&MathExpressionProps{
	Expression: jsii.String("errors + throttles"),
	UsingMetrics: map[string]IMetric{
		"errors": fn.metricErrors(),
		"throttles": fn.metricThrottles(),
	},
})
```

You can use `MathExpression` objects like any other metric, including using
them in other math expressions:

```go
var fn Function
var allProblems MathExpression


problemPercentage := cloudwatch.NewMathExpression(&MathExpressionProps{
	Expression: jsii.String("(problems / invocations) * 100"),
	UsingMetrics: map[string]IMetric{
		"problems": allProblems,
		"invocations": fn.metricInvocations(),
	},
})
```

Like `Metric`, a `MathExpression` can be hidden from a graph by setting
`visible: false`. This keeps the expression available (for example, as an input
to another expression) while removing its line from the widget:

```go
var fn Function
var dashboard Dashboard


errorRate := cloudwatch.NewMathExpression(&MathExpressionProps{
	Expression: jsii.String("errors / invocations * 100"),
	UsingMetrics: map[string]IMetric{
		"errors": fn.metricErrors(),
		"invocations": fn.metricInvocations(),
	},
	Visible: jsii.Boolean(false),
})

dashboard.AddWidgets(cloudwatch.NewGraphWidget(&GraphWidgetProps{
	Left: &[]IMetric{
		fn.metricInvocations(),
		errorRate,
	},
}))
```

The array form of `MAX`, `MIN`, `AVG` and `SUM` (for example `MAX([m1, m2])`)
only accepts time series. CloudWatch rejects an array that mixes a metric with a
scalar number, so an alarm using it fails to deploy.
See [Metric math syntax and functions](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/using-metric-math.html#metric-math-syntax-functions-list)
for the arguments each function accepts.

### Metric ID Usage in Math Expressions

When metrics have custom IDs, you can reference them directly in math expressions.

```go
var fn Function


invocations := fn.metricInvocations(&MetricOptions{
	Id: jsii.String("lambda_invocations"),
})

errors := fn.metricErrors(&MetricOptions{
	Id: jsii.String("lambda_errors"),
})
```

When metrics have predefined IDs, they can be referenced directly in math expressions by their ID without requiring the `usingMetrics` property.

```go
errorRate := cloudwatch.NewMathExpression(&MathExpressionProps{
	Expression: jsii.String("lambda_errors / lambda_invocations * 100"),
	Label: jsii.String("Error Rate (%)"),
})
```

### Search Expressions

Search expressions allow you to dynamically discover and display metrics that match specific criteria, making them ideal for monitoring dynamic infrastructure where the exact metrics aren't known in advance. A single search expression can return up to 500 time series.

#### Using SearchExpression Class

Following is an example of a search expression that returns all CPUUtilization metrics with the graph showing the Average statistic with an aggregation period of 5 minutes:

```go
cpuUtilization := cloudwatch.NewSearchExpression(&SearchExpressionProps{
	Expression: jsii.String("SEARCH('{AWS/EC2,InstanceId} MetricName=\"CPUUtilization\"', 'Average', 900)"),
	Label: jsii.String("EC2 CPU Utilization"),
	Color: jsii.String("#ff7f0e"),
})
```

Cross-account and cross-region search expressions are also supported. Use
the `searchAccount` and `searchRegion` properties to specify the account
and/or region to evaluate the search expression against.

```go
crossAccountSearch := cloudwatch.NewSearchExpression(&SearchExpressionProps{
	Expression: jsii.String("SEARCH('{AWS/Lambda,FunctionName} MetricName=\"Invocations\"', 'Sum', 300)"),
	SearchAccount: jsii.String("123456789012"),
	SearchRegion: jsii.String("us-west-2"),
	Label: jsii.String("Production Lambda Invocations"),
})
```

Like `Metric` and `MathExpression`, a `SearchExpression` can be hidden from a
graph by setting `visible: false`. The time series stay on the widget without
being rendered, so they can still be toggled on in the CloudWatch console:

```go
var dashboard Dashboard


hiddenSearch := cloudwatch.NewSearchExpression(&SearchExpressionProps{
	Expression: jsii.String("SEARCH('{AWS/EC2,InstanceId} MetricName=\"CPUUtilization\"', 'Average', 300)"),
	Label: jsii.String("EC2 CPU Utilization"),
	Visible: jsii.Boolean(false),
})

dashboard.AddWidgets(cloudwatch.NewGraphWidget(&GraphWidgetProps{
	Left: &[]IMetric{
		hiddenSearch,
	},
}))
```

### Aggregation

To graph or alarm on metrics you must aggregate them first, using a function
like `Average` or a percentile function like `P99`. By default, most Metric objects
returned by CDK libraries will be configured as `Average` over `300 seconds` (5 minutes).
The exception is if the metric represents a count of discrete events, such as
failures. In that case, the Metric object will be configured as `Sum` over `300 seconds`, i.e. it represents the number of times that event occurred over the
time period.

If you want to change the default aggregation of the Metric object (for example,
the function or the period), you can do so by passing additional parameters
to the metric function call:

```go
var fn Function


minuteErrorRate := fn.metricErrors(&MetricOptions{
	Statistic: cloudwatch.Stats_AVERAGE(),
	Period: awscdk.Duration_Minutes(jsii.Number(1)),
	Label: jsii.String("Lambda failure rate"),
})
```

The `statistic` field accepts a `string`; the `cloudwatch.Stats` object has a
number of predefined factory functions that help you constructs strings that are
appropriate for CloudWatch. The `metricErrors` function also allows changing the
metric label or color, which will be useful when embedding them in graphs (see
below).

> Rates versus Sums
>
> The reason for using `Sum` to count discrete events is that *some* events are
> emitted as either `0` or `1` (for example `Errors` for a Lambda) and some are
> only emitted as `1` (for example `NumberOfMessagesPublished` for an SNS
> topic).
>
> In case `0`-metrics are emitted, it makes sense to take the `Average` of this
> metric: the result will be the fraction of errors over all executions.
>
> If `0`-metrics are not emitted, the `Average` will always be equal to `1`,
> and not be very useful.
>
> In order to simplify the mental model of `Metric` objects, we default to
> aggregating using `Sum`, which will be the same for both metrics types. If you
> happen to know the Metric you want to alarm on makes sense as a rate
> (`Average`) you can always choose to change the statistic.

### Available Aggregation Statistics

For your metrics aggregation, you can use the following statistics:

| Statistic                |    Short format     |                 Long format                  | Factory name         |
| ------------------------ | :-----------------: | :------------------------------------------: | -------------------- |
| SampleCount (n)          |         ❌          |                      ❌                      | `Stats.SAMPLE_COUNT` |
| Average (avg)            |         ❌          |                      ❌                      | `Stats.AVERAGE`      |
| Sum                      |         ❌          |                      ❌                      | `Stats.SUM`          |
| Minimum (min)            |         ❌          |                      ❌                      | `Stats.MINIMUM`      |
| Maximum (max)            |         ❌          |                      ❌                      | `Stats.MAXIMUM`      |
| Interquartile mean (IQM) |         ❌          |                      ❌                      | `Stats.IQM`          |
| Percentile (p)           |        `p99`        |                      ❌                      | `Stats.p(99)`        |
| Winsorized mean (WM)     | `wm99` = `WM(:99%)` | `WM(x:y) \| WM(x%:y%) \| WM(x%:) \| WM(:y%)` | `Stats.wm(10, 90)`   |
| Trimmed count (TC)       | `tc99` = `TC(:99%)` | `TC(x:y) \| TC(x%:y%) \| TC(x%:) \| TC(:y%)` | `Stats.tc(10, 90)`   |
| Trimmed sum (TS)         | `ts99` = `TS(:99%)` | `TS(x:y) \| TS(x%:y%) \| TS(x%:) \| TS(:y%)` | `Stats.ts(10, 90)`   |
| Percentile rank (PR)     |         ❌          |        `PR(x:y) \| PR(x:) \| PR(:y)`         | `Stats.pr(10, 5000)` |

The most common values are provided in the `cloudwatch.Stats` class. You can provide any string if your statistic is not in the class.

Read more at [CloudWatch statistics definitions](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Statistics-definitions.html).

```go
var hostedZone HostedZone


cloudwatch.NewMetric(&MetricProps{
	Namespace: jsii.String("AWS/Route53"),
	MetricName: jsii.String("DNSQueries"),
	DimensionsMap: map[string]*string{
		"HostedZoneId": hostedZone.hostedZoneId,
	},
	Statistic: cloudwatch.Stats_SAMPLE_COUNT(),
	Period: awscdk.Duration_Minutes(jsii.Number(5)),
})

cloudwatch.NewMetric(&MetricProps{
	Namespace: jsii.String("AWS/Route53"),
	MetricName: jsii.String("DNSQueries"),
	DimensionsMap: map[string]*string{
		"HostedZoneId": hostedZone.hostedZoneId,
	},
	Statistic: cloudwatch.Stats_P(jsii.Number(99)),
	Period: awscdk.Duration_*Minutes(jsii.Number(5)),
})

cloudwatch.NewMetric(&MetricProps{
	Namespace: jsii.String("AWS/Route53"),
	MetricName: jsii.String("DNSQueries"),
	DimensionsMap: map[string]*string{
		"HostedZoneId": hostedZone.hostedZoneId,
	},
	Statistic: jsii.String("TS(7.5%:90%)"),
	Period: awscdk.Duration_*Minutes(jsii.Number(5)),
})
```

### Labels

Metric labels are displayed in the legend of graphs that include the metrics.

You can use [dynamic labels](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/graph-dynamic-labels.html)
to show summary information about the displayed time series
in the legend. For example, if you use:

```go
var fn Function


minuteErrorRate := fn.metricErrors(&MetricOptions{
	Statistic: cloudwatch.Stats_SUM(),
	Period: awscdk.Duration_Hours(jsii.Number(1)),

	// Show the maximum hourly error count in the legend
	Label: jsii.String("[max: ${MAX}] Lambda failure rate"),
})
```

As the metric label, the maximum value in the visible range will
be shown next to the time series name in the graph's legend.

If the metric is a math expression producing more than one time series, the
maximum will be individually calculated and shown for each time series produce
by the math expression.

## Alarms

Alarms can be created on metrics in one of two ways. Either create an `Alarm`
object, passing the `Metric` object to set the alarm on:

```go
var fn Function


cloudwatch.NewAlarm(this, jsii.String("Alarm"), &AlarmProps{
	Metric: fn.metricErrors(),
	Threshold: jsii.Number(100),
	EvaluationPeriods: jsii.Number(2),
})
```

Alternatively, you can call `metric.createAlarm()`:

```go
var fn Function


fn.metricErrors().CreateAlarm(this, jsii.String("Alarm"), &CreateAlarmOptions{
	Threshold: jsii.Number(100),
	EvaluationPeriods: jsii.Number(2),
})
```

The most important properties to set while creating an Alarms are:

* `threshold`: the value to compare the metric against.
* `comparisonOperator`: the comparison operation to use, defaults to `metric >= threshold`.
* `evaluationPeriods`: how many consecutive periods the metric has to be
  breaching the threshold for the alarm to trigger.

To create a cross-account alarm, make sure you have enabled [cross-account functionality](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Cross-Account-Cross-Region.html) in CloudWatch. Then, set the `account` property in the `Metric` object either manually or via the `metric.attachTo()` method.

Please note that it is **not possible** to:

* Create a cross-Account alarm that has `evaluateLowSampleCountPercentile: "ignore"`. The reason is that the only
  way to pass an AccountID is to use the [`Metrics` field of the Alarm resource](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudwatch-alarm.html#cfn-cloudwatch-alarm-metrics). If we use the `Metrics` field, the CloudWatch event that is
  used to evaluate the Alarm doesn't have a `SampleCount` field anymore ("[When CloudWatch evaluates alarms, periods are aggregated into single data points](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Create-alarm-on-metric-math-expression.html)"). The result is that the Alarm cannot evaluate at all.
* Create a cross-Region alarm ([source](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Cross-Account-Cross-Region.html)).

### Alarm warm-up periods

A warm-up period delays alarm evaluation after an alarm is created. This reduces noise while a new
resource or service starts to publish data: during warm-up the alarm stays in `INSUFFICIENT_DATA` and
does not perform alarm actions. By default the warm-up ends early as soon as enough metric data is
available to fill the evaluation window (`period` x `evaluationPeriods`); set
`onlyStartEvaluatingAfterWarmUpPeriodEnds` to wait for the whole warm-up period instead.

```go
var fn Function


cloudwatch.NewAlarm(this, jsii.String("Alarm"), &AlarmProps{
	Metric: fn.metricErrors(),
	Threshold: jsii.Number(100),
	EvaluationPeriods: jsii.Number(2),
	WarmUpConfiguration: &AlarmWarmUpConfiguration{
		WarmUpPeriod: awscdk.Duration_Minutes(jsii.Number(10)),
		OnlyStartEvaluatingAfterWarmUpPeriodEnds: jsii.Boolean(true),
	},
})
```

`warmUpPeriod` must be a whole number of minutes between 1 minute and 2 days (2880 minutes).

Warm-up applies once, when the alarm is created. Changing `warmUpConfiguration` on an alarm that is still
in its warm-up period changes or ends the warm-up; other updates to the alarm leave the warm-up in progress.
Adding or changing `warmUpConfiguration` on an alarm whose warm-up has already ended updates the stored
configuration but does not start a new warm-up period.

Warm-up is available for metric alarms, including metric math, Metrics Insights queries (with or without
`GROUP BY`) and `AnomalyDetectionAlarm`. It is not available for `PromQLAlarm` or `CompositeAlarm`.
See [Alarm warm-up periods](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/alarm-warm-up.html)
in the CloudWatch User Guide.

### Alarm Actions

To add actions to an alarm, use the integration classes from the
`aws-cdk-lib/aws-cloudwatch-actions` package. For example, to post a message to
an SNS topic when an alarm breaches, do the following:

```go
import cw_actions "github.com/aws/aws-cdk-go/awscdk"
var alarm Alarm


topic := sns.NewTopic(this, jsii.String("Topic"))
alarm.AddAlarmAction(cw_actions.NewSnsAction(topic))
```

#### Notification formats

Alarms can be created in one of two "formats":

* With "top-level parameters" (these are the classic style of CloudWatch Alarms).
* With a list of metrics specifications (these are the modern style of CloudWatch Alarms).

For backwards compatibility, CDK will try to create classic, top-level CloudWatch alarms
as much as possible, unless you are using features that cannot be expressed in that format.
Features that require the new-style alarm format are:

* Metric math
* Cross-account metrics
* Labels

The difference between these two does not impact the functionality of the alarm
in any way, *except* that the format of the notifications the Alarm generates is
different between them. This affects both the notifications sent out over SNS,
as well as the EventBridge events generated by this Alarm. If you are writing
code to consume these notifications, be sure to handle both formats.

### Composite Alarms

[Composite Alarms](https://aws.amazon.com/about-aws/whats-new/2020/03/amazon-cloudwatch-now-allows-you-to-combine-multiple-alarms/)
can be created from existing Alarm resources.

```go
var alarm1 Alarm
var alarm2 Alarm
var alarm3 Alarm
var alarm4 Alarm


alarmRule := cloudwatch.AlarmRule_AnyOf(cloudwatch.AlarmRule_AllOf(cloudwatch.AlarmRule_AnyOf(alarm1, cloudwatch.AlarmRule_FromAlarm(alarm2, cloudwatch.AlarmState_OK), alarm3), cloudwatch.AlarmRule_Not(cloudwatch.AlarmRule_FromAlarm(alarm4, cloudwatch.AlarmState_INSUFFICIENT_DATA)), cloudwatch.AlarmRule_AtLeast(cloudwatch.AlarmState_ALARM, &AtLeastOptions{
	Operands: &[]IAlarm{
		alarm1,
		alarm2,
		alarm3,
	},
	Threshold: cloudwatch.AtLeastThreshold_Count(jsii.Number(2)),
}), cloudwatch.AlarmRule_AtLeastNot(cloudwatch.AlarmState_OK, &AtLeastOptions{
	Operands: &[]IAlarm{
		alarm1,
		alarm2,
		alarm3,
	},
	Threshold: cloudwatch.AtLeastThreshold_Percentage(jsii.Number(60)),
})), cloudwatch.AlarmRule_FromBoolean(jsii.Boolean(false)))

cloudwatch.NewCompositeAlarm(this, jsii.String("MyAwesomeCompositeAlarm"), &CompositeAlarmProps{
	AlarmRule: AlarmRule,
})
```

#### Actions Suppressor

If you want to disable actions of a Composite Alarm based on a certain condition, you can use [Actions Suppression](https://www.amazonaws.cn/en/new/2022/amazon-cloudwatch-supports-composite-alarm-actions-suppression/).

```go
var alarm1 Alarm
var alarm2 Alarm
var onAlarmAction IAlarmAction
var onOkAction IAlarmAction
var actionsSuppressor Alarm


alarmRule := cloudwatch.AlarmRule_AnyOf(alarm1, alarm2)

myCompositeAlarm := cloudwatch.NewCompositeAlarm(this, jsii.String("MyAwesomeCompositeAlarm"), &CompositeAlarmProps{
	AlarmRule: AlarmRule,
	ActionsSuppressor: ActionsSuppressor,
})
myCompositeAlarm.AddAlarmAction(onAlarmAction)
myCompositeAlarm.AddOkAction(onOkAction)
```

In the provided example, if `actionsSuppressor` is in `ALARM` state, `onAlarmAction` won't be triggered even if `myCompositeAlarm` goes into `ALARM` state.
Similar, if `actionsSuppressor` is in `ALARM` state and `myCompositeAlarm` goes from `ALARM` into `OK` state, `onOkAction` won't be triggered.

### Wall clock evaluation windows

By default, an alarm evaluates the most recent data points as they arrive (a *sliding window*).
You can instead align the evaluated range to fixed clock boundaries that match the alarm's period,
such as the top of the hour, midnight, or the start of the calendar week (a *wall clock window*).
Choose a wall clock window when monitoring is tied to a business or calendar period; it also avoids
false alarms that can occur when events span rolling window boundaries.

```go
var metric Metric


cloudwatch.NewAlarm(this, jsii.String("WallClockAlarm"), &AlarmProps{
	Metric: metric.With(&MetricOptions{
		Period: awscdk.Duration_Hours(jsii.Number(1)),
	}),
	Threshold: jsii.Number(100),
	EvaluationPeriods: jsii.Number(1),
	EvaluationWindow: cloudwatch.EvaluationWindow_WallClockWindow(&WallClockWindowOptions{
		TimeZone: awscdk.TimeZone_AMERICA_NEW_YORK(),
	}),
})
```

The optional `timeZone` determines where the clock boundaries fall. Use a predefined IANA zone such as
`TimeZone.AMERICA_NEW_YORK` or `TimeZone.ASIA_KOLKATA`, or `TimeZone.of()` with a fixed UTC offset
(`'+05:30'`, `'-08:00'`, `'Z'`) or an offset-prefixed identifier (`'UTC+05:30'`, `'GMT-08:00'`); the
offset must be a multiple of 5 minutes. Only IANA zones follow daylight saving time transitions. If not
specified, UTC is used. `EvaluationWindow.slidingWindow()` selects the default behavior explicitly.

Wall clock windows work with single-metric alarms, metric math alarms, Metrics Insights alarms,
and anomaly detection alarms. They are not available for high-resolution alarms, composite alarms,
or PromQL alarms, and all metric periods must be one of 1 minute, 5 minutes, 1 hour, 1 day, or
1 week. For Metrics Insights alarms, CloudWatch reserves one extra period to align a wall clock
window, so `period x (evaluationPeriods + 1)` must be 3 hours or less (a 1-hour period allows at most
2 evaluation periods). See [Alarm evaluation window](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/alarm-evaluation-window.html)
in the CloudWatch User Guide.

### A note on units

In CloudWatch, Metrics datums are emitted with units, such as `seconds` or
`bytes`. When `Metric` objects are given a `unit` attribute, it will be used to
*filter* the stream of metric datums for datums emitted using the same `unit`
attribute.

In particular, the `unit` field is *not* used to rescale datums or alarm threshold
values (for example, it cannot be used to specify an alarm threshold in
*Megabytes* if the metric stream is being emitted as *bytes*).

You almost certainly don't want to specify the `unit` property when creating
`Metric` objects (which will retrieve all datums regardless of their unit),
unless you have very specific requirements. Note that in any case, CloudWatch
only supports filtering by `unit` for Alarms, not in Dashboard graphs.

Please see the following GitHub issue for a discussion on real unit
calculations in CDK: https://github.com/aws/aws-cdk/issues/5595

## Anomaly Detection Alarms

CloudWatch anomaly detection applies machine learning algorithms to create a model of expected metric behavior. You can use anomaly detection to:

* Detect anomalies with minimal configuration
* Visualize expected metric behavior
* Create alarms that trigger when metrics deviate from expected patterns

### Creating an Anomaly Detection Alarm

To build an Anomaly Detection Alarm, you should create a MathExpression that
uses an `ANOMALY_DETECTION_BAND()` function, and use one of the band comparison
operators (see the next section). Anomaly Detection Alarms have a dynamic
threshold, not a fixed one, so the value for `threshold` is ignored. Specify the
value `0` or use the symbolic `Alarm.ANOMALY_DETECTION_NO_THRESHOLD` value.

You can use the `AnomalyDetectionAlarm` class for convenience, which takes care
of building the right metric math expression and passing in a magic value for
the treshold for you:

```go
// Create a metric
metric := cloudwatch.NewMetric(&MetricProps{
	Namespace: jsii.String("AWS/EC2"),
	MetricName: jsii.String("CPUUtilization"),
	Statistic: jsii.String("Average"),
	Period: awscdk.Duration_Hours(jsii.Number(1)),
})

// Create an anomaly detection alarm
alarm := cloudwatch.NewAnomalyDetectionAlarm(this, jsii.String("AnomalyAlarm"), &AnomalyDetectionAlarmProps{
	Metric: metric,
	EvaluationPeriods: jsii.Number(1),

	// Number of standard deviations for the band (default: 2)
	StdDevs: jsii.Number(2),
	// Alarm outside on either side of the band, or just below or above it (default: outside)
	ComparisonOperator: cloudwatch.ComparisonOperator_LESS_THAN_LOWER_OR_GREATER_THAN_UPPER_THRESHOLD,
	AlarmDescription: jsii.String("Alarm when metric is outside the expected band"),
})
```

### Comparison Operators for Anomaly Detection

When creating an anomaly detection alarm, you must use one of the following comparison operators:

* `LESS_THAN_LOWER_OR_GREATER_THAN_UPPER_THRESHOLD`: Alarm when the metric is outside the band, on either side of it
* `GREATER_THAN_UPPER_THRESHOLD`: Alarm only when the metric is above the band
* `LESS_THAN_LOWER_THRESHOLD`: Alarm only when the metric is below the band

For more information on anomaly detection in CloudWatch, see the [AWS documentation](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Anomaly_Detection.html).

## PromQL Alarms

PromQL alarms evaluate a [PromQL](https://prometheus.io/docs/prometheus/latest/querying/basics/) instant query against metrics ingested through the CloudWatch OTLP endpoint on a recurring schedule. All matching time series returned by the query are considered breaching, and each is tracked independently as a *contributor*.

### How PromQL Alarms Differ from Standard CloudWatch Alarms

The existing `Alarm` construct is designed around the standard CloudWatch alarm model: a metric, a comparison operator, a threshold, and evaluation periods. PromQL alarms have a fundamentally different configuration model:

* Instead of using alarm condition (threshold + comparison), all matching time series returned by the PromQL alarm query are considered to be breaching.
* Instead of `evaluationPeriods` and `period`, PromQL alarms use `evaluationInterval`, `pendingPeriod`, and `recoveryPeriod`.
* PromQL alarms do not use `MetricName`, `Namespace`, `Statistic`, `Dimensions`, or `Threshold` properties.
* PromQL alarms only work with metrics ingested through the CloudWatch OTLP endpoint. Standard CloudWatch namespace metrics (e.g., `AWS/EC2`, `AWS/Lambda`) are not queryable via PromQL.

### Creating a PromQL Alarm

```go
cloudwatch.NewPromQLAlarm(this, jsii.String("HighCpuAlarm"), &PromQLAlarmProps{
	AlarmName: jsii.String("HighCpuAlarm"),
	AlarmDescription: jsii.String("Alarm when average CPU exceeds 80%"),
	Query: jsii.String("avg(cpu_utilization_percent) > 80"),
	EvaluationInterval: awscdk.Duration_Seconds(jsii.Number(60)),
})
```

### Pending and Recovery Periods

Use `pendingPeriod` to require a contributor to breach continuously for a duration before entering ALARM state (equivalent to Prometheus `for` duration). Use `recoveryPeriod` to require a contributor to stop breaching for a duration before returning to OK state (equivalent to Prometheus `keep_firing_for` duration).

```go
cloudwatch.NewPromQLAlarm(this, jsii.String("HighLatencyAlarm"), &PromQLAlarmProps{
	AlarmDescription: jsii.String("P99 latency exceeds 500ms for 5 minutes"),
	Query: jsii.String("histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m])) > 0.5"),
	EvaluationInterval: awscdk.Duration_Seconds(jsii.Number(60)),
	PendingPeriod: awscdk.Duration_*Seconds(jsii.Number(300)),
	RecoveryPeriod: awscdk.Duration_*Seconds(jsii.Number(600)),
})
```

### Adding Actions

`PromQLAlarm` extends `AlarmBase`, so you can add alarm, OK, and insufficient-data actions the same way as standard alarms:

```go
import "github.com/aws/aws-cdk-go/awscdk"

var topic Topic


alarm := cloudwatch.NewPromQLAlarm(this, jsii.String("ServiceDownAlarm"), &PromQLAlarmProps{
	Query: jsii.String("up == 0"),
	EvaluationInterval: awscdk.Duration_Seconds(jsii.Number(60)),
	PendingPeriod: awscdk.Duration_*Seconds(jsii.Number(300)),
	RecoveryPeriod: awscdk.Duration_*Seconds(jsii.Number(300)),
})

alarm.AddAlarmAction(cloudwatch_actions.NewSnsAction(topic))
alarm.AddOkAction(cloudwatch_actions.NewSnsAction(topic))
```

### Importing an Existing PromQL Alarm

```go
importedByArn := cloudwatch.PromQLAlarm_FromPromQLAlarmArn(this, jsii.String("ImportedAlarm"), jsii.String("arn:aws:cloudwatch:us-east-1:123456789012:alarm:MyPromQLAlarm"))

importedByName := cloudwatch.PromQLAlarm_FromPromQLAlarmName(this, jsii.String("ImportedByName"), jsii.String("MyPromQLAlarm"))
```

### Using in Composite Alarms

Since `PromQLAlarm` implements `IAlarm`, it can be used in composite alarm rules alongside standard alarms:

```go
var promqlAlarm PromQLAlarm
var standardAlarm Alarm


cloudwatch.NewCompositeAlarm(this, jsii.String("CompositeAlarm"), &CompositeAlarmProps{
	AlarmRule: cloudwatch.AlarmRule_AllOf(promqlAlarm, standardAlarm),
})
```

## Alarm Mute Rules

Alarm Mute Rules is a CloudWatch feature that provides you a mechanism to
automatically mute alarm actions during predefined time windows.
When you create a mute rule, you define specific time periods and target
alarms whose actions will be muted.
CloudWatch will continue monitoring and evaluating alarm states while preventing
unwanted notifications or automated alarm actions during expected operational events.

```go
var alarm1 Alarm
var alarm2 Alarm


alarmMuteRule := cloudwatch.NewAlarmMuteRule(this, jsii.String("AlarmMuteRule"), &AlarmMuteRuleProps{
	Alarms: &[]IAlarmRef{
		alarm1,
	},
	// Defines the mute period begins at 0:00 everyday in UTC
	Schedule: cloudwatch.ScheduleExpression_Cron(&CronOptions{
		Minute: jsii.String("0"),
		Hour: jsii.String("0"),
	}),
	// Specifies the mute rule lasts 1 hour.
	Duration: awscdk.Duration_Hours(jsii.Number(1)),
})

// The mute target can be added after construction.
alarmMuteRule.AddAlarm(alarm2)
```

For more information on alarm mute rules, see the [AWS documentation](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/alarm-mute-rules.html).

## Log Alarms

Log alarms evaluate a scheduled CloudWatch Logs query against one or more log
groups and alarm on the aggregated results. Instead of a metric, a `LogAlarm`
runs a query on a schedule and compares an aggregation of the results (for
example `count(*)`) against a threshold using an M-out-of-N evaluation.

### How Log Alarms Differ from Standard CloudWatch Alarms

The standard `Alarm` construct is built around a metric, a comparison operator,
a threshold, and evaluation periods. Log alarms have a different model:

* Instead of a metric, a log alarm runs a scheduled query (`queryString`) against log groups.
* Instead of `evaluationPeriods` and `datapointsToAlarm`, log alarms use `queryResultsToEvaluate` (N) and `queryResultsToAlarm` (M).
* The alarm can optionally include matching log lines in its notifications via `actionLogLines`.

### Creating a Log Alarm

```go
import logs "github.com/aws/aws-cdk-go/awscdk"

var logGroup LogGroup


cloudwatch.NewLogAlarm(this, jsii.String("ErrorRateAlarm"), &LogAlarmProps{
	Threshold: jsii.Number(5),
	ComparisonOperator: cloudwatch.ComparisonOperator_GREATER_THAN_THRESHOLD,
	QueryResultsToEvaluate: jsii.Number(3),
	QueryResultsToAlarm: jsii.Number(2),
	QueryString: jsii.String("fields @message | filter @message like /ERROR/"),
	AggregationExpression: jsii.String("count(*)"),
	LogGroups: &[]ILogGroupRef{
		logGroup,
	},
	ScheduleRate: awscdk.Duration_Minutes(jsii.Number(5)),
})
```

Each run queries the window that ends at the run's scheduled time and starts `scheduleRate` before it, so consecutive runs cover adjacent windows. Set `scheduleStartTimeOffset` and `scheduleEndTimeOffset` to query a different window, for example to wait for late-arriving logs.

The construct creates the scheduled query role and grants it query access to `logGroups`. Pass `scheduledQueryRole` to supply your own role instead. That role must trust `logs.amazonaws.com`.

### Selecting Log Groups in the Query

Omit `logGroups` when the query selects its own log groups with a `SOURCE` command. The construct cannot know those log groups at synthesis time, so it grants query access to every log group in the alarm's account and region. It emits a synthesis-time warning about that grant.

```go
cloudwatch.NewLogAlarm(this, jsii.String("SourceQueryAlarm"), &LogAlarmProps{
	Threshold: jsii.Number(5),
	ComparisonOperator: cloudwatch.ComparisonOperator_GREATER_THAN_THRESHOLD,
	QueryResultsToEvaluate: jsii.Number(3),
	QueryResultsToAlarm: jsii.Number(2),
	QueryString: jsii.String("SOURCE logGroups(namePrefix: ['/aws/lambda/']) | fields @message | filter @message like /ERROR/"),
	AggregationExpression: jsii.String("count(*)"),
	ScheduleRate: awscdk.Duration_Minutes(jsii.Number(5)),
})
```

### Querying Encrypted Log Groups

A log group encrypted with a KMS key can only be queried with `kms:Decrypt` on that key.
The construct does not grant it.
Grant it to the scheduled query role yourself:

```go
var logGroupKey IKey
var logAlarm LogAlarm


logGroupKey.GrantDecrypt(logAlarm.ScheduledQueryRole)
```

### Including Log Lines in Notifications

Set `actionLogLines` to include matching log lines in alarm notifications.
A role that lets CloudWatch read the log lines is auto-created.
Pass `role` to supply your own instead.
Set `alarmName` to a literal name to scope the auto-created role's trust policy to this alarm.
With a generated name, that trust policy matches any alarm in the account and region.

The log lines are delivered verbatim to the alarm action targets.
Those targets may reach a wider audience than the source log group.
Shape the output with `fields` in the query.
Mask sensitive data with CloudWatch Logs data protection.
Restrict and encrypt the targets.

```go
import logs "github.com/aws/aws-cdk-go/awscdk"

var logGroup LogGroup


cloudwatch.NewLogAlarm(this, jsii.String("ErrorRateAlarm"), &LogAlarmProps{
	Threshold: jsii.Number(5),
	ComparisonOperator: cloudwatch.ComparisonOperator_GREATER_THAN_THRESHOLD,
	QueryResultsToEvaluate: jsii.Number(3),
	QueryResultsToAlarm: jsii.Number(2),
	ActionLogLines: &LogAlarmActionLogLines{
		Count: jsii.Number(10),
	},
	QueryString: jsii.String("fields @message | filter @message like /ERROR/"),
	AggregationExpression: jsii.String("count(*)"),
	LogGroups: &[]ILogGroupRef{
		logGroup,
	},
	ScheduleRate: awscdk.Duration_Minutes(jsii.Number(5)),
})
```

### Adding Actions

`LogAlarm` extends `AlarmBase`, so you can add alarm, OK, and insufficient-data
actions the same way as standard alarms:

```go
import cw_actions "github.com/aws/aws-cdk-go/awscdk"

var logAlarm LogAlarm
var topic Topic


logAlarm.AddAlarmAction(cw_actions.NewSnsAction(topic))
```

Log alarms dispatch a narrower set of action types than metric alarms.
Each action list accepts at most 5 actions.
See [PutLogAlarm](https://docs.aws.amazon.com/AmazonCloudWatch/latest/APIReference/API_PutLogAlarm.html) for the action types each alarm state supports.
Adding an action of a type log alarms do not dispatch emits a synthesis-time warning.
The type is only checked when the action ARN is known at synthesis time.

The warning's context carries the action ARN's `service` and `resource` type, and the alarm `state` that triggers the action.
Acknowledge it with a `where` filter on those keys to suppress it only for matching actions:

```go
import "github.com/aws/aws-cdk-go/awscdk"

var logAlarm LogAlarm


awscdk.Validations_Of(logAlarm).Acknowledge(&Acknowledgment{
	Id: jsii.String("aws-cdk-lib/aws-cloudwatch:logAlarmUnsupportedAction"),
	Reason: jsii.String("this OpsItem action is attached to the OK state intentionally"),
	Where: map[string]interface{}{
		"service": jsii.String("ssm"),
		"resource": jsii.String("opsitem"),
		"state": cloudwatch.AlarmState_OK,
	},
})
```

### Delaying Evaluation with a Warm-Up Period

Set `warmUp` to hold the alarm in `INSUFFICIENT_DATA` for a period after
it is created or updated. This reduces alarm noise while a new resource starts
publishing data. Alarm actions are not performed during the warm-up period.

```go
import logs "github.com/aws/aws-cdk-go/awscdk"

var logGroup LogGroup


cloudwatch.NewLogAlarm(this, jsii.String("ErrorRateAlarm"), &LogAlarmProps{
	Threshold: jsii.Number(5),
	QueryResultsToEvaluate: jsii.Number(1),
	QueryString: jsii.String("fields @message | filter @message like /ERROR/"),
	AggregationExpression: jsii.String("count(*)"),
	LogGroups: &[]ILogGroupRef{
		logGroup,
	},
	ScheduleRate: awscdk.Duration_Minutes(jsii.Number(5)),
	WarmUp: &LogAlarmWarmUp{
		WarmUpPeriod: awscdk.Duration_*Minutes(jsii.Number(30)),
	},
})
```

By default the alarm ends the warm-up period early once it has enough data to fill its
evaluation window. Set `onlyStartEvaluatingAfterWarmUpPeriodEnds` to make it wait for
the whole period.

### Tagging a Log Alarm

`tags` applies to the alarm.
The scheduled query that backs the alarm is a separate CloudWatch Logs resource.
Tag it through `scheduledQueryTags`:

```go
import logs "github.com/aws/aws-cdk-go/awscdk"

var logGroup LogGroup


cloudwatch.NewLogAlarm(this, jsii.String("TaggedAlarm"), &LogAlarmProps{
	Threshold: jsii.Number(5),
	QueryResultsToEvaluate: jsii.Number(1),
	QueryString: jsii.String("fields @message | filter @message like /ERROR/"),
	AggregationExpression: jsii.String("count(*)"),
	LogGroups: &[]ILogGroupRef{
		logGroup,
	},
	ScheduleRate: awscdk.Duration_Minutes(jsii.Number(5)),
	Tags: map[string]*string{
		"team": jsii.String("payments"),
	},
	ScheduledQueryTags: map[string]*string{
		"team": jsii.String("payments"),
	},
})
```

### Importing an Existing Log Alarm

```go
importedByArn := cloudwatch.LogAlarm_FromLogAlarmArn(this, jsii.String("ImportedAlarm"), jsii.String("arn:aws:cloudwatch:us-east-1:123456789012:alarm:MyLogAlarm"))

importedByName := cloudwatch.LogAlarm_FromLogAlarmName(this, jsii.String("ImportedByName"), jsii.String("MyLogAlarm"))
```

## Dashboards

Dashboards are set of Widgets stored server-side which can be accessed quickly
from the AWS console. Available widgets are graphs of a metric over time, the
current value of a metric, or a static piece of Markdown which explains what the
graphs mean.

The following widgets are available:

* `GraphWidget` -- shows any number of metrics on both the left and right
  vertical axes.
* `AlarmWidget` -- shows the graph and alarm line for a single alarm.
* `SingleValueWidget` -- shows the current value of a set of metrics.
* `TextWidget` -- shows some static Markdown.
* `AlarmStatusWidget` -- shows the status of your alarms in a grid view.

### Graph widget

A graph widget can display any number of metrics on either the `left` or
`right` vertical axis:

```go
var dashboard Dashboard
var executionCountMetric Metric
var errorCountMetric Metric


dashboard.AddWidgets(cloudwatch.NewGraphWidget(&GraphWidgetProps{
	Title: jsii.String("Executions vs error rate"),

	Left: &[]IMetric{
		executionCountMetric,
	},

	Right: &[]IMetric{
		errorCountMetric.With(&MetricOptions{
			Statistic: cloudwatch.Stats_AVERAGE(),
			Label: jsii.String("Error rate"),
			Color: cloudwatch.Color_GREEN(),
		}),
	},
}))
```

Using the methods `addLeftMetric()` and `addRightMetric()` you can add metrics to a graph widget later on.

Graph widgets can also display annotations attached to the left or right y-axis or the x-axis.

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewGraphWidget(&GraphWidgetProps{
	// ...

	LeftAnnotations: &[]HorizontalAnnotation{
		&HorizontalAnnotation{
			Value: jsii.Number(1800),
			Label: awscdk.Duration_Minutes(jsii.Number(30)).ToHumanString(),
			Color: cloudwatch.Color_RED(),
		},
		&HorizontalAnnotation{
			Value: jsii.Number(3600),
			Label: jsii.String("1 hour"),
			Color: jsii.String("#2ca02c"),
		},
	},
	VerticalAnnotations: &[]VerticalAnnotation{
		&VerticalAnnotation{
			Date: jsii.String("2022-10-19T00:00:00Z"),
			Label: jsii.String("Deployment"),
			Color: cloudwatch.Color_RED(),
		},
	},
}))
```

The graph legend can be adjusted from the default position at bottom of the widget.

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewGraphWidget(&GraphWidgetProps{
	// ...

	LegendPosition: cloudwatch.LegendPosition_RIGHT,
}))
```

The graph can publish live data within the last minute that has not been fully aggregated.

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewGraphWidget(&GraphWidgetProps{
	// ...

	LiveData: jsii.Boolean(true),
}))
```

The graph view can be changed from default 'timeSeries' to 'bar' or 'pie'.

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewGraphWidget(&GraphWidgetProps{
	// ...

	View: cloudwatch.GraphWidgetView_BAR,
}))
```

The `displayLabelsOnChart` property can be set to `true` to show labels on the chart. Note that this only has an effect when the `view` property is set to `cloudwatch.GraphWidgetView.PIE`.

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewGraphWidget(&GraphWidgetProps{
	// ...

	View: cloudwatch.GraphWidgetView_PIE,
	DisplayLabelsOnChart: jsii.Boolean(true),
}))
```

The `start` and `end` properties can be used to specify the time range for each graph widget independently from those of the dashboard.
The parameters can be specified at `GraphWidget`, `GaugeWidget`, and `SingleValueWidget`.

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewGraphWidget(&GraphWidgetProps{
	// ...

	Start: jsii.String("-P7D"),
	End: jsii.String("2018-12-17T06:00:00.000Z"),
}))
```

### Table Widget

A `TableWidget` can display any number of metrics in tabular form.

```go
var dashboard Dashboard
var executionCountMetric Metric


dashboard.AddWidgets(cloudwatch.NewTableWidget(&TableWidgetProps{
	Title: jsii.String("Executions"),
	Metrics: &[]IMetric{
		executionCountMetric,
	},
}))
```

The `layout` property can be used to invert the rows and columns of the table.
The default `cloudwatch.TableLayout.HORIZONTAL` means that metrics are shown in rows and datapoints in columns.
`cloudwatch.TableLayout.VERTICAL` means that metrics are shown in columns and datapoints in rows.

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewTableWidget(&TableWidgetProps{
	// ...

	Layout: cloudwatch.TableLayout_VERTICAL,
}))
```

The `summary` property allows customizing the table to show summary columns (`columns` sub property),
whether to make the summary columns sticky remaining in view while scrolling (`sticky` sub property),
and to optionally only present summary columns (`hideNonSummaryColumns` sub property).

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewTableWidget(&TableWidgetProps{
	// ...

	Summary: &TableSummaryProps{
		Columns: &[]TableSummaryColumn{
			cloudwatch.TableSummaryColumn_AVERAGE,
		},
		HideNonSummaryColumns: jsii.Boolean(true),
		Sticky: jsii.Boolean(true),
	},
}))
```

The `thresholds` property can be used to highlight cells with a color when the datapoint value falls within the threshold.

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewTableWidget(&TableWidgetProps{
	// ...

	Thresholds: &[]TableThreshold{
		cloudwatch.TableThreshold_Above(jsii.Number(1000), cloudwatch.Color_RED()),
		cloudwatch.TableThreshold_Between(jsii.Number(500), jsii.Number(1000), cloudwatch.Color_ORANGE()),
		cloudwatch.TableThreshold_Below(jsii.Number(500), cloudwatch.Color_GREEN()),
	},
}))
```

The `showUnitsInLabel` property can be used to display what unit is associated with a metric in the label column.

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewTableWidget(&TableWidgetProps{
	// ...

	ShowUnitsInLabel: jsii.Boolean(true),
}))
```

The `fullPrecision` property can be used to show as many digits as can fit in a cell, before rounding.

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewTableWidget(&TableWidgetProps{
	// ...

	FullPrecision: jsii.Boolean(true),
}))
```

### Gauge widget

Gauge graph requires the max and min value of the left Y axis, if no value is informed the limits will be from 0 to 100.

```go
var dashboard Dashboard
var errorAlarm Alarm
var gaugeMetric Metric


dashboard.AddWidgets(cloudwatch.NewGaugeWidget(&GaugeWidgetProps{
	Metrics: &[]IMetric{
		gaugeMetric,
	},
	LeftYAxis: &YAxisProps{
		Min: jsii.Number(0),
		Max: jsii.Number(1000),
	},
}))
```

### Alarm widget

An alarm widget shows the graph and the alarm line of a single alarm:

```go
var dashboard Dashboard
var errorAlarm Alarm


dashboard.AddWidgets(cloudwatch.NewAlarmWidget(&AlarmWidgetProps{
	Title: jsii.String("Errors"),
	Alarm: errorAlarm,
}))
```

### Single value widget

A single-value widget shows the latest value of a set of metrics (as opposed
to a graph of the value over time):

```go
var dashboard Dashboard
var visitorCount Metric
var purchaseCount Metric


dashboard.AddWidgets(cloudwatch.NewSingleValueWidget(&SingleValueWidgetProps{
	Metrics: &[]IMetric{
		visitorCount,
		purchaseCount,
	},
}))
```

Show as many digits as can fit, before rounding.

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewSingleValueWidget(&SingleValueWidgetProps{
	Metrics: &[]IMetric{
	},

	FullPrecision: jsii.Boolean(true),
}))
```

Sparkline allows you to glance the trend of a metric by displaying a simplified linegraph below the value. You can't use `sparkline: true` together with `setPeriodToTimeRange: true`

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewSingleValueWidget(&SingleValueWidgetProps{
	Metrics: &[]IMetric{
	},

	Sparkline: jsii.Boolean(true),
}))
```

Period allows you to set the default period for the widget:

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewSingleValueWidget(&SingleValueWidgetProps{
	Metrics: &[]IMetric{
	},

	Period: awscdk.Duration_Minutes(jsii.Number(15)),
}))
```

The widget can show live data published within the last minute that has not been fully aggregated.

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewSingleValueWidget(&SingleValueWidgetProps{
	Metrics: &[]IMetric{
	},

	LiveData: jsii.Boolean(true),
}))
```

### Text widget

A text widget shows an arbitrary piece of MarkDown. Use this to add explanations
to your dashboard:

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewTextWidget(&TextWidgetProps{
	Markdown: jsii.String("# Key Performance Indicators"),
}))
```

Optionally set the TextWidget background to be transparent

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewTextWidget(&TextWidgetProps{
	Markdown: jsii.String("# Key Performance Indicators"),
	Background: cloudwatch.TextWidgetBackground_TRANSPARENT,
}))
```

### Alarm Status widget

An alarm status widget displays instantly the status of any type of alarms and gives the
ability to aggregate one or more alarms together in a small surface.

```go
var dashboard Dashboard
var errorAlarm Alarm


dashboard.AddWidgets(
cloudwatch.NewAlarmStatusWidget(&AlarmStatusWidgetProps{
	Alarms: &[]IAlarmRef{
		errorAlarm,
	},
}))
```

An alarm status widget only showing firing alarms, sorted by state and timestamp:

```go
var dashboard Dashboard
var errorAlarm Alarm


dashboard.AddWidgets(cloudwatch.NewAlarmStatusWidget(&AlarmStatusWidgetProps{
	Title: jsii.String("Errors"),
	Alarms: &[]IAlarmRef{
		errorAlarm,
	},
	SortBy: cloudwatch.AlarmStatusWidgetSortBy_STATE_UPDATED_TIMESTAMP,
	States: &[]AlarmState{
		cloudwatch.AlarmState_ALARM,
	},
}))
```

### Query results widget

A `LogQueryWidget` shows the results of a query from Logs Insights:

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewLogQueryWidget(&LogQueryWidgetProps{
	LogGroupNames: &[]*string{
		jsii.String("my-log-group"),
	},
	View: cloudwatch.LogQueryVisualizationType_TABLE,
	// The lines will be automatically combined using '\n|'.
	QueryLines: &[]*string{
		jsii.String("fields @message"),
		jsii.String("filter @message like /Error/"),
	},
}))
```

Log Insights QL is the default query language. You may specify an [alternate query language: OpenSearch PPL or SQL](https://aws.amazon.com/blogs/aws/new-amazon-cloudwatch-and-amazon-opensearch-service-launch-an-integrated-analytics-experience/), if desired:

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewLogQueryWidget(&LogQueryWidgetProps{
	LogGroupNames: &[]*string{
		jsii.String("my-log-group"),
	},
	View: cloudwatch.LogQueryVisualizationType_TABLE,
	QueryString: jsii.String("SELECT count(*) as count FROM 'my-log-group'"),
	QueryLanguage: cloudwatch.LogQueryLanguage_SQL,
}))
```

### Custom widget

A `CustomWidget` shows the result of an AWS Lambda function:

```go
var dashboard Dashboard


// Import or create a lambda function
fn := lambda.Function_FromFunctionArn(dashboard, jsii.String("Function"), jsii.String("arn:aws:lambda:us-east-1:123456789012:function:MyFn"))

dashboard.AddWidgets(cloudwatch.NewCustomWidget(&CustomWidgetProps{
	FunctionArn: fn.FunctionArn,
	Title: jsii.String("My lambda baked widget"),
}))
```

You can learn more about custom widgets in the [Amazon Cloudwatch User Guide](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/add_custom_widget_dashboard.html).

### Dashboard Layout

The widgets on a dashboard are visually laid out in a grid that is 24 columns
wide. Normally you specify X and Y coordinates for the widgets on a Dashboard,
but because this is inconvenient to do manually, the library contains a simple
layout system to help you lay out your dashboards the way you want them to.

Widgets have a `width` and `height` property, and they will be automatically
laid out either horizontally or vertically stacked to fill out the available
space.

Widgets are added to a Dashboard by calling `add(widget1, widget2, ...)`.
Widgets given in the same call will be laid out horizontally. Widgets given
in different calls will be laid out vertically. To make more complex layouts,
you can use the following widgets to pack widgets together in different ways:

* `Column`: stack two or more widgets vertically.
* `Row`: lay out two or more widgets horizontally.
* `Spacer`: take up empty space

### Column widget

A column widget contains other widgets and they will be laid out in a
vertical column. Widgets will be put one after another in order.

```go
var widgetA IWidget
var widgetB IWidget


cloudwatch.NewColumn(widgetA, widgetB)
```

You can add a widget after object instantiation with the method
`addWidget()`. Each new widget will be put at the bottom of the column.

### Row widget

A row widget contains other widgets and they will be laid out in a
horizontal row. Widgets will be put one after another in order.
If the total width of the row exceeds the max width of the grid of 24
columns, the row will wrap automatically and adapt its height.

```go
var widgetA IWidget
var widgetB IWidget


cloudwatch.NewRow(widgetA, widgetB)
```

You can add a widget after object instantiation with the method
`addWidget()`.

### Interval duration for dashboard

Interval duration for metrics in dashboard. You can specify `defaultInterval` with
the relative time (e.g. 7 days) as `Duration.days(7)`.

```go
import cw "github.com/aws/aws-cdk-go/awscdk"


dashboard := cw.NewDashboard(this, jsii.String("Dash"), &DashboardProps{
	DefaultInterval: awscdk.Duration_Days(jsii.Number(7)),
})
```

Here, the dashboard would show the metrics for the last 7 days.

### Dashboard variables

Dashboard variables are a convenient way to create flexible dashboards that display different content depending
on the value of an input field within a dashboard. They create a dashboard on which it's possible to quickly switch between
different Lambda functions, Amazon EC2 instances, etc.

You can learn more about Dashboard variables in the [Amazon Cloudwatch User Guide](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/cloudwatch_dashboard_variables.html)

There are two types of dashboard variables available: a property variable and a pattern variable.

* Property variables can change any JSON property in the JSON source of a dashboard like `region`. It can also change the dimension name for a metric.
* Pattern variables use a regular expression pattern to change all or part of a JSON property.

A use case of a **property variable** is a dashboard with the ability to toggle the `region` property to see the same dashboard in different regions:

```go
import "github.com/aws/aws-cdk-go/awscdk"


dashboard := cw.NewDashboard(this, jsii.String("Dash"), &DashboardProps{
	DefaultInterval: awscdk.Duration_Days(jsii.Number(7)),
	Variables: &[]IVariable{
		cw.NewDashboardVariable(&DashboardVariableOptions{
			Id: jsii.String("region"),
			Type: cw.VariableType_PROPERTY,
			Label: jsii.String("Region"),
			InputType: cw.VariableInputType_RADIO,
			Value: jsii.String("region"),
			Values: cw.Values_FromValues(&VariableValue{
				Label: jsii.String("IAD"),
				Value: jsii.String("us-east-1"),
			}, &VariableValue{
				Label: jsii.String("DUB"),
				Value: jsii.String("us-west-2"),
			}),
			DefaultValue: cw.DefaultValue_Value(jsii.String("us-east-1")),
			Visible: jsii.Boolean(true),
		}),
	},
})
```

This example shows how to change `region` everywhere, assuming the current dashboard is showing region `us-east-1` already, by using **pattern variable**

```go
import "github.com/aws/aws-cdk-go/awscdk"


dashboard := cw.NewDashboard(this, jsii.String("Dash"), &DashboardProps{
	DefaultInterval: awscdk.Duration_Days(jsii.Number(7)),
	Variables: &[]IVariable{
		cw.NewDashboardVariable(&DashboardVariableOptions{
			Id: jsii.String("region2"),
			Type: cw.VariableType_PATTERN,
			Label: jsii.String("RegionPattern"),
			InputType: cw.VariableInputType_INPUT,
			Value: jsii.String("us-east-1"),
			DefaultValue: cw.DefaultValue_Value(jsii.String("us-east-1")),
			Visible: jsii.Boolean(true),
		}),
	},
})
```

The following example generates a Lambda function variable, with a radio button for each function. Functions are discovered by a metric query search.
The `values` with `cw.Values.fromSearchComponents` indicates that the values will be populated from `FunctionName` values retrieved from the search expression `{AWS/Lambda,FunctionName} MetricName=\"Duration\"`.
The `defaultValue` with `cw.DefaultValue.FIRST` indicates that the default value will be the first value returned from the search.

```go
import "github.com/aws/aws-cdk-go/awscdk"


dashboard := cw.NewDashboard(this, jsii.String("Dash"), &DashboardProps{
	DefaultInterval: awscdk.Duration_Days(jsii.Number(7)),
	Variables: &[]IVariable{
		cw.NewDashboardVariable(&DashboardVariableOptions{
			Id: jsii.String("functionName"),
			Type: cw.VariableType_PATTERN,
			Label: jsii.String("Function"),
			InputType: cw.VariableInputType_RADIO,
			Value: jsii.String("originalFuncNameInDashboard"),
			// equivalent to cw.Values.fromSearch('{AWS/Lambda,FunctionName} MetricName=\"Duration\"', 'FunctionName')
			Values: cw.Values_FromSearchComponents(&SearchComponents{
				Namespace: jsii.String("AWS/Lambda"),
				Dimensions: &[]*string{
					jsii.String("FunctionName"),
				},
				MetricName: jsii.String("Duration"),
				PopulateFrom: jsii.String("FunctionName"),
			}),
			DefaultValue: cw.DefaultValue_FIRST(),
			Visible: jsii.Boolean(true),
		}),
	},
})
```

You can add a variable after object instantiation with the method `dashboard.addVariable()`.

### Cross-Account Visibility

Both Log and Metric Widget objects support cross-account visibility by allowing you to specify the AWS Account ID that the data (logs or metrics) originates from.

**Prerequisites:**

1. The monitoring account must be set up as a monitoring account
2. The source account must grant permissions to the monitoring account
3. Appropriate IAM roles and policies must be configured

For detailed setup instructions, see [Cross-Account Cross-Region CloudWatch Console](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Cross-Account-Cross-Region.html).

To use this feature, you can set the `accountId` property on `LogQueryWidget`, `GraphWidget`, `AlarmWidget`, `SingleValueWidget`, and `GaugeWidget` constructs:

```go
var dashboard Dashboard


dashboard.AddWidgets(cloudwatch.NewGraphWidget(&GraphWidgetProps{
	// ...
	AccountId: jsii.String("123456789012"),
}))

dashboard.AddWidgets(cloudwatch.NewLogQueryWidget(&LogQueryWidgetProps{
	LogGroupNames: &[]*string{
		jsii.String("my-log-group"),
	},
	// ...
	AccountId: jsii.String("123456789012"),
	QueryLines: &[]*string{
		jsii.String("fields @message"),
	},
}))
```

## CloudWatch Omni

[CloudWatch Omni](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/cloudwatch-omni.html) is an observability
experience for applications and AI agents that users reach through a sign-in URL, with identities they already have in IAM
or IAM Identity Center. Its resources form a tree: a domain configures sign-in, the spaces under a domain give access to
the telemetry of one account and Region, and a space holds content such as dashboards.

### Domains

A domain is the root of CloudWatch Omni in an account. Users reach it at two URLs: one based on the domain ID,
`https://<domain-id>.cloudwatch-omni.global.app.aws`, and one based on the domain name,
`https://<domain-name>.cloudwatch-omni.global.app.aws`. `identityProviders` sets how users sign in: with IAM users and
roles, through IAM Identity Center, or both. An account has at most one domain across all Regions.

```go
domain := cloudwatch.NewDomain(this, jsii.String("Domain"), &DomainProps{
	DomainName: jsii.String("observability"),
	IdentityProviders: &[]IdentityProvider{
		cloudwatch.IdentityProvider_IAM(),
	},
	Tags: map[string]*string{
		"Team": jsii.String("observability"),
	},
})

// The ID-based URL of the domain
awscdk.NewCfnOutput(this, jsii.String("DomainUrl"), &CfnOutputProps{
	Value: domain.DomainEndpointUrl,
})
```

Sign-in through IAM Identity Center needs the Identity Center instance. Give it by ARN, or pass an L1 `CfnInstance`
with `IdentityCenterInstance.fromInstance()`:

```go
cloudwatch.NewDomain(this, jsii.String("Domain"), &DomainProps{
	DomainName: jsii.String("observability"),
	IdentityProviders: &[]IdentityProvider{
		cloudwatch.IdentityProvider_IDC(),
		cloudwatch.IdentityProvider_IAM(),
	},
	IdentityCenterInstance: cloudwatch.IdentityCenterInstance_FromInstanceArn(jsii.String("arn:aws:sso:::instance/ssoins-1a2b3c4d5e6f7a8b")),
})
```

`IdentityProvider.of()` names a provider that has no static member yet.

`identityProviders` that include `IdentityProvider.IDC` require `identityCenterInstance`, and a domain without one fails
synthesis. Without `IdentityProvider.IDC`, users cannot sign in through an `identityCenterInstance`, and synthesis
adds a warning.

By default the domain is retained when it is removed from the stack. Set `removalPolicy: RemovalPolicy.DESTROY` to delete it
with the stack.

To reference an existing domain, use `Domain.fromDomainArn()`, or `Domain.fromDomainId()` when only the ID is known. A domain
referenced by ID has no known ARN, and reading its `domainArn` throws.

```go
byArn := cloudwatch.Domain_FromDomainArn(this, jsii.String("ByArn"), jsii.String("arn:aws:cloudwatch:us-east-1:123456789012:domain/d-abc456"))
byId := cloudwatch.Domain_FromDomainId(this, jsii.String("ById"), jsii.String("d-abc456"))
```

### Spaces

A space gives access to the telemetry of the account and Region it is created in, and controls who can see it. A domain can
contain many spaces, but an account has at most one space per Region, so teams that need separate spaces use separate
accounts or Regions.

A space names its domain with a `DomainIdentifier`. Pass a domain from the same app with `DomainIdentifier.fromDomain()`:

```go
var domain Domain


space := cloudwatch.NewSpace(this, jsii.String("Space"), &SpaceProps{
	Domain: cloudwatch.DomainIdentifier_FromDomain(domain),
	SpaceName: jsii.String("observability"),
	Tags: map[string]*string{
		"Team": jsii.String("observability"),
	},
})
```

In a member account of an organization, the space belongs to the organization domain that the management account created.
That domain is defined in another app, so use its ID. `DomainIdentifier.fromDomainForOrganization()` takes an organization
domain defined in the same app or referenced, such as a `DomainForOrganization` (see
[Organization domains](#organization-domains)). The management account itself cannot create a space
in its organization domain.

```go
space := cloudwatch.NewSpace(this, jsii.String("Space"), &SpaceProps{
	Domain: cloudwatch.DomainIdentifier_FromDomainId(jsii.String("d-abc456")),
	SpaceName: jsii.String("payments"),
})
```

Every space defined in the app knows its domain ID, as `space.domainId`.

#### Data access role

CloudWatch Omni assumes the space's data access role when it gives the space's users access to telemetry. When
`dataAccessRole` is omitted, the construct creates a role that trusts `cloudwatch.amazonaws.com` for `sts:AssumeRole`,
`sts:TagSession`, `sts:SetSourceIdentity` and `sts:SetContext`, on the condition that `aws:SourceAccount` is the stack's
account, and attaches the AWS managed policy `CloudWatchOmniSpaceAccessPolicy`. A role you supply needs the same trust and
permissions. The role is available as `space.dataAccessRole`.

```go
var domain Domain


cloudwatch.NewSpace(this, jsii.String("Space"), &SpaceProps{
	Domain: cloudwatch.DomainIdentifier_FromDomain(domain),
	SpaceName: jsii.String("observability"),
	DataAccessRole: iam.Role_FromRoleArn(this, jsii.String("DataAccessRole"), jsii.String("arn:aws:iam::123456789012:role/MySpaceDataAccessRole")),
})
```

`agentCoreEvaluationRole` sets the role that Amazon Bedrock AgentCore assumes to evaluate the space's agent telemetry. The
construct never creates or changes this role; see the AgentCore
[evaluations prerequisites](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/evaluations-prerequisites.html) for
the trust policy it needs.

The identity that deploys the stack passes the space's roles to the service, so it needs `iam:PassRole` on the data access
role (with `iam:PassedToService` equal to `cloudwatch.amazonaws.com`) and, if set, on the evaluation role (with
`iam:PassedToService` equal to `bedrock-agentcore.amazonaws.com`). The default CDK bootstrap execution role already allows
this.

#### Encryption

By default a space is encrypted with an AWS owned key. Set `encryptionKey` to use a customer managed key:

```go
var domain Domain


key := kms.NewKey(this, jsii.String("Key"))

cloudwatch.NewSpace(this, jsii.String("Space"), &SpaceProps{
	Domain: cloudwatch.DomainIdentifier_FromDomain(domain),
	SpaceName: jsii.String("observability"),
	EncryptionKey: key,
})
```

For a key defined in the app, the construct:

* adds a key-policy statement that allows `cloudwatch.amazonaws.com` to call `kms:Decrypt` and `kms:GenerateDataKey`, on the
  conditions that `aws:SourceAccount` is the stack's account and that both `aws:SourceArn` and the encryption context key
  `aws:cloudwatch:arn` match `arn:<partition>:cloudwatch:<region>:<account>:space/*`;
* allows the data access role to call `kms:Decrypt` and `kms:GenerateDataKey` on the key through
  `cloudwatch.<region>.amazonaws.com`, for the same encryption context; a role imported with `mutable: false` gets no
  statement for an L2 key, so grant it these permissions yourself;
* tags the key with `cw-omni=true`, so that the key permissions in `CloudWatchOmniSpaceAccessPolicy` apply to it.

`encryptionKey` must be a key, not an alias. An L1 `CfnKey` must have an explicit `keyPolicy` that keeps account access,
because adding the statements replaces the default key policy. For a referenced key, such as one from
`kms.Key.fromKeyArn()`, the construct changes nothing: add these statements and the tag to the key yourself. The identity that deploys the stack also needs `kms:DescribeKey`, `kms:Decrypt` and
`kms:GenerateDataKey` on the key, which the default key policy allows to the account.

Removing `encryptionKey` from an existing space moves the space to an AWS owned key in the same deployment, and removes the
key-policy statements, the role statement and the tag that the construct added.

#### Removal and replacement

By default the space is retained when it is removed from the stack or the stack is deleted. Set
`removalPolicy: RemovalPolicy.DESTROY` to delete it with the stack.

The space's `domain` and `dataAccessRole` are create-only. CloudFormation replaces a space by creating the new space before
it deletes the old one, and an account has at most one space per Region, so changing either of them, including switching
between the default data access role and a role you supply, fails the deployment and rolls it back, and the old space
stays as it was. To move a space to another domain or data access role, delete the space in one deployment and create it
again in the next. Deleting a space deletes everything in it, such as its dashboards, alerts, access profiles and access
grants.

To reference an existing space, use `Space.fromSpaceArn()`, or `Space.fromSpaceAttributes()` to also give its domain ID,
which an access grant on the space needs:

```go
byArn := cloudwatch.Space_FromSpaceArn(this, jsii.String("ByArn"), jsii.String("arn:aws:cloudwatch:us-east-1:123456789012:space/abcd1234-5678-90ab-cdef-1234567890ab"))
withDomain := cloudwatch.Space_FromSpaceAttributes(this, jsii.String("WithDomain"), &SpaceAttributes{
	SpaceArn: jsii.String("arn:aws:cloudwatch:us-east-1:123456789012:space/abcd1234-5678-90ab-cdef-1234567890ab"),
	DomainId: jsii.String("d-abc456"),
})
```

### Omni dashboards

A CloudWatch Omni dashboard is a saved arrangement of panels in a space. Its body is one JSON document in the format that
CloudWatch Omni defines. `OmniDashboardBody` produces the body from an object, a string or a file:

```go
var space Space


cloudwatch.NewOmniDashboard(this, jsii.String("ServiceHealth"), &OmniDashboardProps{
	Space: Space,
	OmniDashboardName: jsii.String("service-health"),
	Description: jsii.String("Service health for OrderProcessor"),
	Body: cloudwatch.OmniDashboardBody_FromObject(map[string]interface{}{
		"panels": []interface{}{
			map[string]interface{}{
				"type": jsii.String("markdown"),
				"title": jsii.String("Overview"),
				"layout": map[string]*f64{
					"x": jsii.Number(0),
					"y": jsii.Number(0),
					"w": jsii.Number(60),
					"h": jsii.Number(120),
				},
				"config": map[string]*string{
					"content": jsii.String("Service health for OrderProcessor."),
				},
			},
			map[string]interface{}{
				"type": jsii.String("explore"),
				"title": jsii.String("Lambda errors"),
				"layout": map[string]*f64{
					"x": jsii.Number(0),
					"y": jsii.Number(120),
					"w": jsii.Number(60),
					"h": jsii.Number(400),
				},
				"config": map[string]interface{}{
					"queries": []map[string]*string{
						map[string]*string{
							"queryId": jsii.String("A"),
							"queryLanguage": jsii.String("promql"),
							"queryString": jsii.String("sum(rate(aws_lambda_errors_sum{function_name=\"OrderProcessor\"}[5m]))"),
						},
					},
					"visualization": jsii.String("line"),
				},
			},
		},
	}),
})
```

`OmniDashboardBody.fromString()` takes the JSON as a string. `OmniDashboardBody.fromFile()` reads it from a file when the
dashboard is defined; build the path from `__dirname` so that it does not depend on the directory the app runs in:

```go
var space Space


cloudwatch.NewOmniDashboard(this, jsii.String("FromFile"), &OmniDashboardProps{
	Space: Space,
	OmniDashboardName: jsii.String("from-file"),
	Body: cloudwatch.OmniDashboardBody_FromFile(path.join(__dirname, jsii.String("dashboard.json"))),
})
```

The construct passes the body through without checking it: CloudFormation and the service reject a body they cannot read
when the stack is deployed.

A space, including one referenced with `Space.fromSpaceArn()` or `Space.fromSpaceAttributes()`, can also add the
dashboard itself, with `addOmniDashboard()`:

```go
var space ISpace


space.AddOmniDashboard(jsii.String("Overview"), &OmniDashboardOptions{
	OmniDashboardName: jsii.String("overview"),
	Body: cloudwatch.OmniDashboardBody_FromString(jsii.String("{\"panels\":[]}")),
})
```

The dashboard's `space` is create-only, so moving a dashboard to another space replaces it. Its name, body, description
and tags update in place. Removing `description` leaves the previous description on the dashboard. Who can see and edit a
dashboard is set by the space's access grants, in addition to the IAM permissions that let a principal reach CloudWatch
Omni.

To reference an existing dashboard, use `OmniDashboard.fromOmniDashboardAttributes()` with its space and ID. A dashboard
referenced with `OmniDashboard.fromOmniDashboardArn()` has no known space, because the ARN does not carry it, so reading its
`omniDashboardRef` throws.

```go
var space ISpace


dashboard := cloudwatch.OmniDashboard_FromOmniDashboardAttributes(this, jsii.String("Existing"), &OmniDashboardAttributes{
	Space: Space,
	OmniDashboardId: jsii.String("c3d4e5f6-7a8b-4c9d-8e0f-1a2b3c4d5e6f"),
})
```

`OmniDashboard` and the [`Dashboard`](#dashboards) construct are separate resources. `Dashboard` creates a classic
CloudWatch dashboard (`AWS::CloudWatch::Dashboard`) from widgets and metrics, and `OmniDashboard` creates a CloudWatch Omni
dashboard (`AWS::CloudWatch::OmniDashboard`) in a space. They share no widget or metric classes.

### Access grants

An access grant gives a principal a permission in a space. The principal is who gets access, such as an IAM role or an
IAM Identity Center group, and the permission is either a built-in level that covers the whole space or a list of
specific actions (see [Scoped actions and custom permissions](#scoped-actions-and-custom-permissions)). The built-in
levels are:

* `AccessGrantPermission.READ` (Viewer): read-only access to the whole space, including queries and the Omni agent.
* `AccessGrantPermission.READ_WRITE_DELETE` (Editor): everything a Viewer can do, plus creating, changing and deleting
  resources other than integrations, and managing datasets.
* `AccessGrantPermission.SPACE_ADMIN` (Space Admin): full access, including managing members and their permissions, and
  connecting, changing and removing integrations.

```go
var space Space
var operators IRole


cloudwatch.NewAccessGrant(this, jsii.String("OperatorsView"), &AccessGrantProps{
	Space: Space,
	Principal: cloudwatch.AccessGrantPrincipal_IamRole(operators),
	Permission: cloudwatch.AccessGrantPermission_READ(),
})
cloudwatch.NewAccessGrant(this, jsii.String("SreEditors"), &AccessGrantProps{
	Space: Space,
	Principal: cloudwatch.AccessGrantPrincipal_IdentityCenterGroup(jsii.String("a1b2c3d4-e5f6-7a8b-9c0d-e1f2a3b4c5d6")),
	Permission: cloudwatch.AccessGrantPermission_READ_WRITE_DELETE(),
})
```

`space.addAccessGrant()` defines the grant as a child of the space, with the space filled in:

```go
var space Space
var operators IRole


space.addAccessGrant(jsii.String("OperatorsAdmin"), &AccessGrantOptions{
	Principal: cloudwatch.AccessGrantPrincipal_IamRole(operators),
	Permission: cloudwatch.AccessGrantPermission_SPACE_ADMIN(),
})
```

`AccessGrantPrincipal` sends the identifier that the service expects:

| Factory | Principal type | Principal ID |
| --- | --- | --- |
| `iamRole(role)` | `IAM_ROLE` | The role ARN |
| `iamUser(user)` | `IAM_USER` | The user ARN |
| `accountRoot()` | `IAM_ROOT` | `arn:<partition>:iam::<account>:root` of the account the grant is deployed in |
| `identityCenterUser(options)` | `IDC_USER` | The Identity Store user ID, and optionally user attributes |
| `identityCenterGroup(groupId)` | `IDC_GROUP` | The Identity Store group ID |
| `accessProfile(profile)` | `ACCESS_PROFILE` | The access profile ID |
| `allAlerts()` | `ALERT` | `ALL`, every alert in the space |
| `of(principalType, principalId)` | as given | as given |

An IAM principal must be in the space's account. An
access profile cannot get `SPACE_ADMIN`.

An Identity Center user is selected by user ID, by user attributes, or both. With attributes and no user ID, the grant
applies to every Identity Center user who matches all the attributes, including users added later. With both, it applies
to that user while the user matches the attributes. The attribute keys are `userName`, `active`, `userStatus`,
`displayName`, `email`, `name.givenName`, `name.familyName`, `enterprise.department`, `enterprise.division`,
`enterprise.organization`, `enterprise.costCenter` and `enterprise.employeeNumber`, and the value of `active` is `true` or
`false`.

```go
var space Space


// Every active Identity Center user in the SRE department gets Viewer access
cloudwatch.NewAccessGrant(this, jsii.String("SreDepartmentView"), &AccessGrantProps{
	Space: Space,
	Principal: cloudwatch.AccessGrantPrincipal_IdentityCenterUser(&IdentityCenterUserPrincipalOptions{
		Attributes: map[string]*string{
			"enterprise.department": jsii.String("sre"),
			"active": jsii.String("true"),
		},
	}),
	Permission: cloudwatch.AccessGrantPermission_READ(),
})
```

#### Scoped actions and custom permissions

`AccessGrantPermission.custom()` gives exactly the listed actions, optionally limited to resources, and nothing else. Each
`ScopedAction` lists actions in `service:Action` form, and each `ResourceScope` limits them to one `ScopedResourceType`, to
specific resource ARNs, or to resources with given tags. A grant has at most 20 scoped actions. See
[Custom grant actions](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/omni-custom-grant-actions.html) for
the actions and what each one needs; for example, viewing a dashboard also needs the query actions.

```go
var space Space
var sre IRole


// Lists and opens only the dashboards tagged Team=sre
cloudwatch.NewAccessGrant(this, jsii.String("SreDashboards"), &AccessGrantProps{
	Space: Space,
	Principal: cloudwatch.AccessGrantPrincipal_IamRole(sre),
	Permission: cloudwatch.AccessGrantPermission_Custom([]ScopedAction{
		&ScopedAction{
			Actions: &[]*string{
				jsii.String("cloudwatch:ListOmniDashboards"),
				jsii.String("cloudwatch:GetOmniDashboard"),
			},
			Resources: &[]ResourceScope{
				&ResourceScope{
					ResourceType: cloudwatch.ScopedResourceType_OMNI_DASHBOARD(),
					Tags: map[string]*string{
						"Team": jsii.String("sre"),
					},
				},
			},
		},
	}),
})
```

`contextConditions` limits which integration target a `cloudwatch:InvokeIntegration` request can name: `channelNames`
for Slack channels and `serviceIds` for PagerDuty services. Use one key per scoped action, and put Slack and PagerDuty in
separate scoped actions.

```go
var space Space
var responders IRole


// Posts only to the Slack channels oncall-alerts and sre
cloudwatch.NewAccessGrant(this, jsii.String("SlackResponders"), &AccessGrantProps{
	Space: Space,
	Principal: cloudwatch.AccessGrantPrincipal_IamRole(responders),
	Permission: cloudwatch.AccessGrantPermission_Custom([]ScopedAction{
		&ScopedAction{
			Actions: &[]*string{
				jsii.String("cloudwatch:InvokeIntegration"),
			},
			ContextConditions: map[string][]*string{
				"channelNames": []*string{
					jsii.String("oncall-alerts"),
					jsii.String("sre"),
				},
			},
		},
	}),
})
```

`withActionScopes()` narrows a built-in level: each scoped action limits only the actions it names, which must belong to
the level, and the principal keeps the rest of the level. To allow only the listed actions, use `custom()`, which lists
every scoped action of a custom permission; `withActionScopes()` throws on a custom permission.

On `ScopedResourceType.DATASET`, a `dataScope` limits which rows of telemetry the principal can read. A row matches when
it matches every condition of any one `RowScopeGroup`, and a condition matches when the field equals one of its values.
The conditions filter only the signal types in `signalTypes`: the principal reads every row of a signal type the list
does not name. Dataset scopes allow the actions `GetRecords`, `GetMetricData` and `ListMetrics`.

A data scope filters log and trace rows at read time; it is not a containment boundary. It does not filter metrics, and it
does not apply to dataset creation and export, AI-assisted summaries or prompt playground runs, so a principal that can
build a dataset can still reach the filtered rows. Scope or leave out those actions as well. See
[Control access to your space](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/omni-control-access-to-your-space.html).

```go
var space Space
var checkoutTeam IRole


// Viewer access, with log and trace queries filtered to rows where
// (service.name = checkout AND environment = prod) OR (service.name = payments)
cloudwatch.NewAccessGrant(this, jsii.String("CheckoutView"), &AccessGrantProps{
	Space: Space,
	Principal: cloudwatch.AccessGrantPrincipal_IamRole(checkoutTeam),
	Permission: cloudwatch.AccessGrantPermission_READ().WithActionScopes([]ScopedAction{
		&ScopedAction{
			Actions: &[]*string{
				jsii.String("cloudwatch:GetRecords"),
				jsii.String("cloudwatch:GetMetricData"),
				jsii.String("cloudwatch:ListMetrics"),
			},
			Resources: &[]ResourceScope{
				&ResourceScope{
					ResourceType: cloudwatch.ScopedResourceType_DATASET(),
					DataScope: &DataScope{
						SignalTypes: &[]SignalType{
							cloudwatch.SignalType_LOGS(),
							cloudwatch.SignalType_TRACES(),
						},
						RowScopeGroups: &[]RowScopeGroup{
							&RowScopeGroup{
								Conditions: &[]RowScope{
									&RowScope{
										Field: jsii.String("resource['attributes']['service.name']"),
										Values: &[]*string{
											jsii.String("checkout"),
										},
									},
									&RowScope{
										Field: jsii.String("resource['attributes']['deployment.environment.name']"),
										Values: &[]*string{
											jsii.String("prod"),
										},
									},
								},
							},
							&RowScopeGroup{
								Conditions: &[]RowScope{
									&RowScope{
										Field: jsii.String("resource['attributes']['service.name']"),
										Values: &[]*string{
											jsii.String("payments"),
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}),
})
```

A principal with several grants gets the union of what they allow, so a grant without a row scope gives the full view
whatever the others limit.

`AccessGrantPermission.assumeAccessProfile()` lets a principal run as an access profile. It renders a custom permission
with the action `cloudwatch:AssumeAccessProfile` on the profile's ARN. `AccessGrantPrincipal.allAlerts()` names every
alert in the space and accepts only this permission:

```go
var space Space
var profile AccessProfile


cloudwatch.NewAccessGrant(this, jsii.String("AlertsAssumeProfile"), &AccessGrantProps{
	Space: Space,
	Principal: cloudwatch.AccessGrantPrincipal_AllAlerts(),
	Permission: cloudwatch.AccessGrantPermission_AssumeAccessProfile(profile),
})
```

`ScopedResourceType.of()` and `SignalType.of()` name values that have no static member yet.

#### Domain ID and replacement

An access grant needs the ID of its space's domain. A `Space` or `CfnSpace` of the app carries it, and so does a space
referenced with `Space.fromSpaceAttributes({ spaceArn, domainId })`. For a space that does not carry it, such as one
referenced with `Space.fromSpaceArn()`, pass `domain`; without it, the grant throws at synthesis. When the space carries
a domain ID, `domain` is not used.

```go
var sre IRole


space := cloudwatch.Space_FromSpaceArn(this, jsii.String("Space"), jsii.String("arn:aws:cloudwatch:us-east-1:123456789012:space/abcd1234-5678-90ab-cdef-1234567890ab"))
space.AddAccessGrant(jsii.String("SreView"), &AccessGrantOptions{
	Domain: cloudwatch.DomainIdentifier_FromDomainId(jsii.String("d-abc456")),
	Principal: cloudwatch.AccessGrantPrincipal_IamRole(sre),
	Permission: cloudwatch.AccessGrantPermission_READ(),
})
```

Every property of an access grant is create-only, so any change to a grant replaces it. Unlike the CloudFormation default,
the `AWS::CloudWatch::AccessGrant` resource type declares the replacement strategy `delete_then_create`: CloudFormation
deletes the old grant before it creates the new one, and the principal has no access in between. This includes tags, and
tags added with `Tags.of()` to a scope that contains the grant, so a tag change on a stack replaces every grant in it. When
`accessGrantName` is omitted, the construct generates a name from the construct path.

The service does not delete the last grant that gives Space Admin access in a space, so replacing or removing that grant
fails. Before you change or remove it, add another Space Admin grant. The identity that creates a space gets a
service-managed Space Admin grant, so a grant defined in the app is usually not the last one. See
[Manage space members and permissions](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/omni-manage-space-members-and-permissions.html).

To reference an existing access grant, use `AccessGrant.fromAccessGrantArn()`:

```go
grant := cloudwatch.AccessGrant_FromAccessGrantArn(this, jsii.String("Grant"), jsii.String("arn:aws:cloudwatch:us-east-1:123456789012:access-grant/0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d"))
```

### Access profiles

An access profile is an identity in a space for work that runs when no one is signed in, such as an alert that evaluates
its query on a schedule. A profile has no access of its own: access grants whose principal is the profile decide what it
can read, and grants with `AccessGrantPermission.assumeAccessProfile()` decide who can run as it. `space` takes any
`ISpaceRef`, so a `Space`, a `CfnSpace` or a referenced space works.

```go
var space Space


profile := cloudwatch.NewAccessProfile(this, jsii.String("ReadersProfile"), &AccessProfileProps{
	Space: Space,
	AccessProfileName: jsii.String("readers"),
	Description: jsii.String("Read-only access profile for the service space."),
})
```

`accessProfileName`, `description` and `tags` update in place, and a change to `space` replaces the profile. Removing
`description` leaves the previous description on the profile. An update to the profile also replaces every access grant
in the stack that refers to it, both the grants to the profile and the `assumeAccessProfile()` grants, because every
property of an access grant is create-only. A replaced grant is deleted before its replacement is created, so the
access it gives stops until the new grant exists.

`profile.addAccessGrant()` defines an access grant in the profile's space whose principal is the profile, as a child of
the profile. It takes the same options as `space.addAccessGrant()` without `principal`, and the service rejects
`AccessGrantPermission.SPACE_ADMIN` for a profile. The two grants below give the profile the same permission; they differ
only in their construct path, and so in their generated `accessGrantName`:

```go
var profile AccessProfile


profile.addAccessGrant(jsii.String("View"), &AccessProfileGrantOptions{
	Permission: cloudwatch.AccessGrantPermission_READ(),
})

cloudwatch.NewAccessGrant(this, jsii.String("ProfileView"), &AccessGrantProps{
	Space: profile.Space,
	Principal: cloudwatch.AccessGrantPrincipal_AccessProfile(profile),
	Permission: cloudwatch.AccessGrantPermission_READ(),
})
```

To reference an existing access profile, use `AccessProfile.fromAccessProfileAttributes()` with its space and ID. The
profile's ARN does not carry the ID of its space, so there is no method that takes only the ARN. A referenced profile
also has `addAccessGrant()`:

```go
var space ISpace


profile := cloudwatch.AccessProfile_FromAccessProfileAttributes(this, jsii.String("Profile"), &AccessProfileAttributes{
	Space: Space,
	AccessProfileId: jsii.String("cw-ap-123456789012-use1-readers-a1b2c3d4"),
})
profile.AddAccessGrant(jsii.String("View"), &AccessProfileGrantOptions{
	Permission: cloudwatch.AccessGrantPermission_READ(),
})
```

### Organization domains

An organization in AWS Organizations that uses CloudWatch Omni in many accounts can configure sign-in once, with an
organization domain, instead of a domain in each account. The organization domain is defined in the management account,
the spaces of the member accounts belong to it, and organization access grants give principals administrative access to
it. Before you create an organization domain, enable trusted access for CloudWatch in AWS Organizations. See
[Set up CloudWatch Omni for your organization](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/omni-set-up-omni-for-your-organization.html).

Deploy this stack to the management account:

```go
orgDomain := cloudwatch.NewDomainForOrganization(this, jsii.String("OrgDomain"), &DomainForOrganizationProps{
	DomainName: jsii.String("org-observability"),
	IdentityProviders: &[]IdentityProvider{
		cloudwatch.IdentityProvider_IDC(),
	},
	IdentityCenterInstance: cloudwatch.IdentityCenterInstance_FromInstanceArn(jsii.String("arn:aws:sso:::instance/ssoins-1a2b3c4d5e6f7a8b")),
})

orgDomain.addAccessGrant(jsii.String("PlatformAdmins"), &DomainAccessGrantForOrganizationOptions{
	AccessGrantName: jsii.String("platform-admins"),
	Principal: cloudwatch.DomainAccessGrantForOrganizationPrincipal_IdentityCenterGroup(jsii.String("a1b2c3d4-e5f6-7a8b-9c0d-e1f2a3b4c5d6")),
})
```

When the organization domain uses IAM Identity Center, deploy it in the primary Region of the Identity Center instance.
The Region of an organization domain cannot change after it is created. As with an account domain, `IdentityProvider.IDC`
requires `identityCenterInstance`, and an `identityCenterInstance` without `IdentityProvider.IDC` produces a warning.

A member account creates its spaces in its own stacks and names the organization domain by ID (see [Spaces](#spaces)).
`DomainForOrganization.fromDomainForOrganizationId()` and `DomainForOrganization.fromDomainForOrganizationArn()` reference
an existing organization domain:

```go
orgDomain := cloudwatch.DomainForOrganization_FromDomainForOrganizationId(this, jsii.String("OrgDomain"), jsii.String("d-abc456"))

cloudwatch.NewSpace(this, jsii.String("Space"), &SpaceProps{
	Domain: cloudwatch.DomainIdentifier_FromDomainForOrganization(orgDomain),
	SpaceName: jsii.String("payments"),
})
```

An organization domain referenced by ID has no known ARN, and reading its `domainForOrganizationArn` throws.

Creating an organization access grant requires a domain admin: a principal with an `ADMIN` organization access grant on
the domain. When the stack creates the organization domain, the service gives the deployment role that grant. For a
referenced organization domain that was created elsewhere, such as on the CloudWatch Omni setup page, a domain admin in
the management account must first add an `ADMIN` organization access grant for the stack's CloudFormation execution role
before `addAccessGrant()` or `DomainAccessGrantForOrganization` can deploy.

#### Organization domain rules

* An organization has at most one organization domain. It is created, updated and deleted from the management account.
* The management account cannot create an organization domain while it has an account `Domain`, and an account cannot
  create its own `Domain` while an organization domain governs it. The management account cannot create a space in the
  organization domain.
* The service gives an `ADMIN` grant to the identity that creates the organization domain. Under CloudFormation that is
  the deployment role, not a person, so add organization access grants for the people who administer the domain.
* By default the organization domain, and the domain access role the construct creates for it, are retained when they are
  removed from the stack. Set `removalPolicy: RemovalPolicy.DESTROY` to delete both with the stack.
* `domainAccessRole` is create-only. CloudFormation replaces a resource by creating the new one before it deletes the old
  one, and an organization has at most one organization domain, so a change to the role, including between the default
  role and a supplied one, fails the deployment. To change the role, delete the organization domain and create it again:
  deploy `removalPolicy: RemovalPolicy.DESTROY` first, then remove the domain in one deployment and add it back with the
  new role in the next.

#### Domain access role

CloudWatch Omni assumes the domain access role to manage the organization domain. When `domainAccessRole` is omitted, the
construct creates a role that trusts `cloudwatch.amazonaws.com` for `sts:AssumeRole`, `sts:TagSession` and
`sts:SetContext`, on the conditions that `aws:SourceAccount` is the stack's account and `aws:SourceArn` matches
`arn:<partition>:cloudwatch:*:<account>:organization-domain/*`, and attaches the AWS managed policy
`CloudWatchOmniDomainAccessPolicy`. The source ARN is a pattern because the ID of the organization domain is not known
when the role is created. A role you supply needs the same trust and permissions: the service checks that it can assume
the role when it creates the organization domain, and the deployment fails if it cannot. The role is available as
`orgDomain.domainAccessRole`.

```go
cloudwatch.NewDomainForOrganization(this, jsii.String("OrgDomain"), &DomainForOrganizationProps{
	DomainName: jsii.String("org-observability"),
	IdentityProviders: &[]IdentityProvider{
		cloudwatch.IdentityProvider_IAM(),
	},
	DomainAccessRole: iam.Role_FromRoleArn(this, jsii.String("DomainAccessRole"), jsii.String("arn:aws:iam::123456789012:role/MyOmniDomainAccessRole")),
})
```

The identity that deploys the stack passes the domain access role to the service, so it needs `iam:PassRole` on the
role, with `iam:PassedToService` equal to `cloudwatch.amazonaws.com`. The default CDK bootstrap execution role already
allows this.

#### Organization access grants

An organization access grant gives a principal administrative access to the organization domain. It always confers the
`ADMIN` permission, so it has no `permission` property. `DomainAccessGrantForOrganizationPrincipal` sends the identifier
that the service expects:

| Factory | Principal type | Principal ID |
| --- | --- | --- |
| `iamRole(role)` | `IAM_ROLE` | The role ARN |
| `iamUser(user)` | `IAM_USER` | The user ARN |
| `accountRoot()` | `IAM_ROOT` | `arn:<partition>:iam::<account>:root` of the account the grant is deployed in |
| `identityCenterUser(options)` | `IDC_USER` | The Identity Store user ID, and optionally user attributes |
| `identityCenterGroup(groupId)` | `IDC_GROUP` | The Identity Store group ID |
| `of(principalType, principalId)` | as given | as given |

An IAM principal must be in the management account or a delegated administrator account. An Identity Center user is
selected as for an access grant (see [Access grants](#access-grants)).

```go
var orgDomain DomainForOrganization
var platformAdmins IRole


cloudwatch.NewDomainAccessGrantForOrganization(this, jsii.String("PlatformAdmins"), &DomainAccessGrantForOrganizationProps{
	Domain: orgDomain,
	Principal: cloudwatch.DomainAccessGrantForOrganizationPrincipal_IamRole(platformAdmins),
})
```

Every property of an organization access grant is create-only, and the resource type declares the replacement strategy
`delete_then_create`, so any change replaces the grant and the principal has no access in between. This includes tags,
and tags added with `Tags.of()` to a scope that contains the grant. When `accessGrantName` is omitted, the construct
generates a name from the construct path.

To reference an existing organization access grant, use `DomainAccessGrantForOrganization.fromDomainAccessGrantForOrganizationArn()`:

```go
grant := cloudwatch.DomainAccessGrantForOrganization_FromDomainAccessGrantForOrganizationArn(this, jsii.String("Grant"), jsii.String("arn:aws:cloudwatch:us-east-1:123456789012:organization-access-grant/0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d"))
```
