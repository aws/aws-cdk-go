package previewawsgameliftmixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskinesisfirehose"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawss3"
)

// Builder for CfnGameSessionQueueLogsMixin to generate QUEUE_PLACEMENT_LOGS for CfnGameSessionQueue.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as gamelift_mixins } from '@aws-cdk/mixins-preview/aws-gamelift';
//   const cfnGameSessionQueueQueuePlacementLogs = new gamelift_mixins.CfnGameSessionQueueQueuePlacementLogs();
//
type CfnGameSessionQueueQueuePlacementLogs interface {
	// Delivers logs to a pre-created delivery destination.
	//
	// Supported destinations are S3, CWL, FH
	// You are responsible for setting up the correct permissions for your delivery destination, toDestination() does not set up any permissions for you.
	// Delivery destinations that are imported from another stack using CfnDeliveryDestination.fromDeliveryDestinationArn() or CfnDeliveryDestination.fromDeliveryDestinationName() are supported by toDestination().
	ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnGameSessionQueueQueuePlacementLogsDestProps) CfnGameSessionQueueLogsMixin
	// Send logs to a Firehose Delivery Stream.
	ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnGameSessionQueueQueuePlacementLogsFirehoseProps) CfnGameSessionQueueLogsMixin
	// Send logs to a CloudWatch Log Group.
	ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnGameSessionQueueQueuePlacementLogsLogGroupProps) CfnGameSessionQueueLogsMixin
	// Send logs to an S3 Bucket.
	ToS3(bucket interfacesawss3.IBucketRef, props *CfnGameSessionQueueQueuePlacementLogsS3Props) CfnGameSessionQueueLogsMixin
}

// The jsii proxy struct for CfnGameSessionQueueQueuePlacementLogs
type jsiiProxy_CfnGameSessionQueueQueuePlacementLogs struct {
	_ byte // padding
}

// Experimental.
func NewCfnGameSessionQueueQueuePlacementLogs() CfnGameSessionQueueQueuePlacementLogs {
	_init_.Initialize()

	j := jsiiProxy_CfnGameSessionQueueQueuePlacementLogs{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_gamelift.mixins.CfnGameSessionQueueQueuePlacementLogs",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnGameSessionQueueQueuePlacementLogs_Override(c CfnGameSessionQueueQueuePlacementLogs) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_gamelift.mixins.CfnGameSessionQueueQueuePlacementLogs",
		nil, // no parameters
		c,
	)
}

func (c *jsiiProxy_CfnGameSessionQueueQueuePlacementLogs) ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnGameSessionQueueQueuePlacementLogsDestProps) CfnGameSessionQueueLogsMixin {
	if err := c.validateToDestinationParameters(destination, props); err != nil {
		panic(err)
	}
	var returns CfnGameSessionQueueLogsMixin

	_jsii_.Invoke(
		c,
		"toDestination",
		[]interface{}{destination, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnGameSessionQueueQueuePlacementLogs) ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnGameSessionQueueQueuePlacementLogsFirehoseProps) CfnGameSessionQueueLogsMixin {
	if err := c.validateToFirehoseParameters(deliveryStream, props); err != nil {
		panic(err)
	}
	var returns CfnGameSessionQueueLogsMixin

	_jsii_.Invoke(
		c,
		"toFirehose",
		[]interface{}{deliveryStream, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnGameSessionQueueQueuePlacementLogs) ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnGameSessionQueueQueuePlacementLogsLogGroupProps) CfnGameSessionQueueLogsMixin {
	if err := c.validateToLogGroupParameters(logGroup, props); err != nil {
		panic(err)
	}
	var returns CfnGameSessionQueueLogsMixin

	_jsii_.Invoke(
		c,
		"toLogGroup",
		[]interface{}{logGroup, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnGameSessionQueueQueuePlacementLogs) ToS3(bucket interfacesawss3.IBucketRef, props *CfnGameSessionQueueQueuePlacementLogsS3Props) CfnGameSessionQueueLogsMixin {
	if err := c.validateToS3Parameters(bucket, props); err != nil {
		panic(err)
	}
	var returns CfnGameSessionQueueLogsMixin

	_jsii_.Invoke(
		c,
		"toS3",
		[]interface{}{bucket, props},
		&returns,
	)

	return returns
}

