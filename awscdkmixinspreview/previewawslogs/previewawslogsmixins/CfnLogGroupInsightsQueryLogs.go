package previewawslogsmixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskinesisfirehose"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawss3"
)

// Builder for CfnLogGroupLogsMixin to generate INSIGHTS_QUERY_LOGS for CfnLogGroup.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as logs_mixins } from '@aws-cdk/mixins-preview/aws-logs';
//   const cfnLogGroupInsightsQueryLogs = new logs_mixins.CfnLogGroupInsightsQueryLogs();
//
type CfnLogGroupInsightsQueryLogs interface {
	// Delivers logs to a pre-created delivery destination.
	//
	// Supported destinations are S3, CWL, FH
	// You are responsible for setting up the correct permissions for your delivery destination, toDestination() does not set up any permissions for you.
	// Delivery destinations that are imported from another stack using CfnDeliveryDestination.fromDeliveryDestinationArn() or CfnDeliveryDestination.fromDeliveryDestinationName() are supported by toDestination().
	ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnLogGroupInsightsQueryLogsDestProps) CfnLogGroupLogsMixin
	// Send logs to a Firehose Delivery Stream.
	ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnLogGroupInsightsQueryLogsFirehoseProps) CfnLogGroupLogsMixin
	// Send logs to a CloudWatch Log Group.
	ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnLogGroupInsightsQueryLogsLogGroupProps) CfnLogGroupLogsMixin
	// Send logs to an S3 Bucket.
	ToS3(bucket interfacesawss3.IBucketRef, props *CfnLogGroupInsightsQueryLogsS3Props) CfnLogGroupLogsMixin
}

// The jsii proxy struct for CfnLogGroupInsightsQueryLogs
type jsiiProxy_CfnLogGroupInsightsQueryLogs struct {
	_ byte // padding
}

// Experimental.
func NewCfnLogGroupInsightsQueryLogs() CfnLogGroupInsightsQueryLogs {
	_init_.Initialize()

	j := jsiiProxy_CfnLogGroupInsightsQueryLogs{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_logs.mixins.CfnLogGroupInsightsQueryLogs",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnLogGroupInsightsQueryLogs_Override(c CfnLogGroupInsightsQueryLogs) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_logs.mixins.CfnLogGroupInsightsQueryLogs",
		nil, // no parameters
		c,
	)
}

func (c *jsiiProxy_CfnLogGroupInsightsQueryLogs) ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnLogGroupInsightsQueryLogsDestProps) CfnLogGroupLogsMixin {
	if err := c.validateToDestinationParameters(destination, props); err != nil {
		panic(err)
	}
	var returns CfnLogGroupLogsMixin

	_jsii_.Invoke(
		c,
		"toDestination",
		[]interface{}{destination, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnLogGroupInsightsQueryLogs) ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnLogGroupInsightsQueryLogsFirehoseProps) CfnLogGroupLogsMixin {
	if err := c.validateToFirehoseParameters(deliveryStream, props); err != nil {
		panic(err)
	}
	var returns CfnLogGroupLogsMixin

	_jsii_.Invoke(
		c,
		"toFirehose",
		[]interface{}{deliveryStream, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnLogGroupInsightsQueryLogs) ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnLogGroupInsightsQueryLogsLogGroupProps) CfnLogGroupLogsMixin {
	if err := c.validateToLogGroupParameters(logGroup, props); err != nil {
		panic(err)
	}
	var returns CfnLogGroupLogsMixin

	_jsii_.Invoke(
		c,
		"toLogGroup",
		[]interface{}{logGroup, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnLogGroupInsightsQueryLogs) ToS3(bucket interfacesawss3.IBucketRef, props *CfnLogGroupInsightsQueryLogsS3Props) CfnLogGroupLogsMixin {
	if err := c.validateToS3Parameters(bucket, props); err != nil {
		panic(err)
	}
	var returns CfnLogGroupLogsMixin

	_jsii_.Invoke(
		c,
		"toS3",
		[]interface{}{bucket, props},
		&returns,
	)

	return returns
}

