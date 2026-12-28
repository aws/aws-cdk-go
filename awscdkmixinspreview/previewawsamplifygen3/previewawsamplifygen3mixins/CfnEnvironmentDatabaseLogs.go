package previewawsamplifygen3mixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskinesisfirehose"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawss3"
)

// Builder for CfnEnvironmentLogsMixin to generate DATABASE_LOGS for CfnEnvironment.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as amplifygen3_mixins } from '@aws-cdk/mixins-preview/aws-amplifygen3';
//   const cfnEnvironmentDatabaseLogs = new amplifygen3_mixins.CfnEnvironmentDatabaseLogs();
//
type CfnEnvironmentDatabaseLogs interface {
	// Delivers logs to a pre-created delivery destination.
	//
	// Supported destinations are S3, CWL, FH
	// You are responsible for setting up the correct permissions for your delivery destination, toDestination() does not set up any permissions for you.
	// Delivery destinations that are imported from another stack using CfnDeliveryDestination.fromDeliveryDestinationArn() or CfnDeliveryDestination.fromDeliveryDestinationName() are supported by toDestination().
	ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnEnvironmentDatabaseLogsDestProps) CfnEnvironmentLogsMixin
	// Send logs to a Firehose Delivery Stream.
	ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnEnvironmentDatabaseLogsFirehoseProps) CfnEnvironmentLogsMixin
	// Send logs to a CloudWatch Log Group.
	ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnEnvironmentDatabaseLogsLogGroupProps) CfnEnvironmentLogsMixin
	// Send logs to an S3 Bucket.
	ToS3(bucket interfacesawss3.IBucketRef, props *CfnEnvironmentDatabaseLogsS3Props) CfnEnvironmentLogsMixin
}

// The jsii proxy struct for CfnEnvironmentDatabaseLogs
type jsiiProxy_CfnEnvironmentDatabaseLogs struct {
	_ byte // padding
}

// Experimental.
func NewCfnEnvironmentDatabaseLogs() CfnEnvironmentDatabaseLogs {
	_init_.Initialize()

	j := jsiiProxy_CfnEnvironmentDatabaseLogs{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentDatabaseLogs",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnEnvironmentDatabaseLogs_Override(c CfnEnvironmentDatabaseLogs) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentDatabaseLogs",
		nil, // no parameters
		c,
	)
}

func (c *jsiiProxy_CfnEnvironmentDatabaseLogs) ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnEnvironmentDatabaseLogsDestProps) CfnEnvironmentLogsMixin {
	if err := c.validateToDestinationParameters(destination, props); err != nil {
		panic(err)
	}
	var returns CfnEnvironmentLogsMixin

	_jsii_.Invoke(
		c,
		"toDestination",
		[]interface{}{destination, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnEnvironmentDatabaseLogs) ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnEnvironmentDatabaseLogsFirehoseProps) CfnEnvironmentLogsMixin {
	if err := c.validateToFirehoseParameters(deliveryStream, props); err != nil {
		panic(err)
	}
	var returns CfnEnvironmentLogsMixin

	_jsii_.Invoke(
		c,
		"toFirehose",
		[]interface{}{deliveryStream, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnEnvironmentDatabaseLogs) ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnEnvironmentDatabaseLogsLogGroupProps) CfnEnvironmentLogsMixin {
	if err := c.validateToLogGroupParameters(logGroup, props); err != nil {
		panic(err)
	}
	var returns CfnEnvironmentLogsMixin

	_jsii_.Invoke(
		c,
		"toLogGroup",
		[]interface{}{logGroup, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnEnvironmentDatabaseLogs) ToS3(bucket interfacesawss3.IBucketRef, props *CfnEnvironmentDatabaseLogsS3Props) CfnEnvironmentLogsMixin {
	if err := c.validateToS3Parameters(bucket, props); err != nil {
		panic(err)
	}
	var returns CfnEnvironmentLogsMixin

	_jsii_.Invoke(
		c,
		"toS3",
		[]interface{}{bucket, props},
		&returns,
	)

	return returns
}

