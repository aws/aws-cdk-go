package awsglue


// Date interval unit for partition projection.
//
// Example:
//   var myDatabase Database
//
//   glue.NewS3Table(this, jsii.String("MyTable"), &S3TableProps{
//   	Database: myDatabase,
//   	Columns: &[]Column{
//   		&Column{
//   			Name: jsii.String("data"),
//   			Type: glue.Schema_STRING(),
//   		},
//   	},
//   	PartitionKeys: &[]Column{
//   		&Column{
//   			Name: jsii.String("date"),
//   			Type: glue.Schema_STRING(),
//   		},
//   	},
//   	DataFormat: glue.DataFormat_JSON(),
//   	PartitionProjection: map[string]PartitionProjectionConfiguration{
//   		"date": glue.PartitionProjectionConfiguration_date(&DatePartitionProjectionConfigurationProps{
//   			Min: jsii.String("2020-01-01"),
//   			Max: jsii.String("2023-12-31"),
//   			Format: jsii.String("yyyy-MM-dd"),
//   			// `step` bundles interval + unit (supply both or neither). Optional at day
//   			// precision or coarser; required when the format is sub-day (e.g. hours).
//   			Step: &DateProjectionStep{
//   				Interval: jsii.Number(1),
//   				IntervalUnit: glue.DateIntervalUnit_DAYS,
//   			},
//   		}),
//   	},
//   })
//
// See: https://docs.aws.amazon.com/athena/latest/ug/partition-projection-supported-types.html#partition-projection-date-type
//
type DateIntervalUnit string

const (
	// Year interval.
	DateIntervalUnit_YEARS DateIntervalUnit = "YEARS"
	// Month interval.
	DateIntervalUnit_MONTHS DateIntervalUnit = "MONTHS"
	// Week interval.
	DateIntervalUnit_WEEKS DateIntervalUnit = "WEEKS"
	// Day interval (default).
	DateIntervalUnit_DAYS DateIntervalUnit = "DAYS"
	// Hour interval.
	DateIntervalUnit_HOURS DateIntervalUnit = "HOURS"
	// Minute interval.
	DateIntervalUnit_MINUTES DateIntervalUnit = "MINUTES"
	// Second interval.
	DateIntervalUnit_SECONDS DateIntervalUnit = "SECONDS"
)

