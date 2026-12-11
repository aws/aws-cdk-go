package awsglue

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

// Factory class for creating partition projection configurations.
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
type PartitionProjectionConfiguration interface {
	// The type of partition projection.
	Type() PartitionProjectionType
}

// The jsii proxy struct for PartitionProjectionConfiguration
type jsiiProxy_PartitionProjectionConfiguration struct {
	_ byte // padding
}

func (j *jsiiProxy_PartitionProjectionConfiguration) Type() PartitionProjectionType {
	var returns PartitionProjectionType
	_jsii_.Get(
		j,
		"type",
		&returns,
	)
	return returns
}


// Create a DATE partition projection configuration.
func PartitionProjectionConfiguration_Date(props *DatePartitionProjectionConfigurationProps) PartitionProjectionConfiguration {
	_init_.Initialize()

	if err := validatePartitionProjectionConfiguration_DateParameters(props); err != nil {
		panic(err)
	}
	var returns PartitionProjectionConfiguration

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_glue.PartitionProjectionConfiguration",
		"date",
		[]interface{}{props},
		&returns,
	)

	return returns
}

// Create an ENUM partition projection configuration.
func PartitionProjectionConfiguration_Enum(props *EnumPartitionProjectionConfigurationProps) PartitionProjectionConfiguration {
	_init_.Initialize()

	if err := validatePartitionProjectionConfiguration_EnumParameters(props); err != nil {
		panic(err)
	}
	var returns PartitionProjectionConfiguration

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_glue.PartitionProjectionConfiguration",
		"enum",
		[]interface{}{props},
		&returns,
	)

	return returns
}

// Create an INJECTED partition projection configuration.
//
// Partition values are injected at query time through the query statement.
// See: https://docs.aws.amazon.com/athena/latest/ug/partition-projection-supported-types.html#partition-projection-injected-type
//
func PartitionProjectionConfiguration_Injected() PartitionProjectionConfiguration {
	_init_.Initialize()

	var returns PartitionProjectionConfiguration

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_glue.PartitionProjectionConfiguration",
		"injected",
		nil, // no parameters
		&returns,
	)

	return returns
}

// Create an INTEGER partition projection configuration.
func PartitionProjectionConfiguration_Integer(props *IntegerPartitionProjectionConfigurationProps) PartitionProjectionConfiguration {
	_init_.Initialize()

	if err := validatePartitionProjectionConfiguration_IntegerParameters(props); err != nil {
		panic(err)
	}
	var returns PartitionProjectionConfiguration

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_glue.PartitionProjectionConfiguration",
		"integer",
		[]interface{}{props},
		&returns,
	)

	return returns
}

