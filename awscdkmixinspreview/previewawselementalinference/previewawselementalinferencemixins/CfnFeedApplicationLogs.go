package previewawselementalinferencemixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskinesisfirehose"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawss3"
)

// Builder for CfnFeedLogsMixin to generate APPLICATION_LOGS for CfnFeed.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as elementalinference_mixins } from '@aws-cdk/mixins-preview/aws-elementalinference';
//   const cfnFeedApplicationLogs = new elementalinference_mixins.CfnFeedApplicationLogs();
//
type CfnFeedApplicationLogs interface {
	// Delivers logs to a pre-created delivery destination.
	//
	// Supported destinations are S3, CWL, FH
	// You are responsible for setting up the correct permissions for your delivery destination, toDestination() does not set up any permissions for you.
	// Delivery destinations that are imported from another stack using CfnDeliveryDestination.fromDeliveryDestinationArn() or CfnDeliveryDestination.fromDeliveryDestinationName() are supported by toDestination().
	ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnFeedApplicationLogsDestProps) CfnFeedLogsMixin
	// Send logs to a Firehose Delivery Stream.
	ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnFeedApplicationLogsFirehoseProps) CfnFeedLogsMixin
	// Send logs to a CloudWatch Log Group.
	ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnFeedApplicationLogsLogGroupProps) CfnFeedLogsMixin
	// Send logs to an S3 Bucket.
	ToS3(bucket interfacesawss3.IBucketRef, props *CfnFeedApplicationLogsS3Props) CfnFeedLogsMixin
}

// The jsii proxy struct for CfnFeedApplicationLogs
type jsiiProxy_CfnFeedApplicationLogs struct {
	_ byte // padding
}

// Experimental.
func NewCfnFeedApplicationLogs() CfnFeedApplicationLogs {
	_init_.Initialize()

	j := jsiiProxy_CfnFeedApplicationLogs{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_elementalinference.mixins.CfnFeedApplicationLogs",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnFeedApplicationLogs_Override(c CfnFeedApplicationLogs) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_elementalinference.mixins.CfnFeedApplicationLogs",
		nil, // no parameters
		c,
	)
}

func (c *jsiiProxy_CfnFeedApplicationLogs) ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnFeedApplicationLogsDestProps) CfnFeedLogsMixin {
	if err := c.validateToDestinationParameters(destination, props); err != nil {
		panic(err)
	}
	var returns CfnFeedLogsMixin

	_jsii_.Invoke(
		c,
		"toDestination",
		[]interface{}{destination, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnFeedApplicationLogs) ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnFeedApplicationLogsFirehoseProps) CfnFeedLogsMixin {
	if err := c.validateToFirehoseParameters(deliveryStream, props); err != nil {
		panic(err)
	}
	var returns CfnFeedLogsMixin

	_jsii_.Invoke(
		c,
		"toFirehose",
		[]interface{}{deliveryStream, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnFeedApplicationLogs) ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnFeedApplicationLogsLogGroupProps) CfnFeedLogsMixin {
	if err := c.validateToLogGroupParameters(logGroup, props); err != nil {
		panic(err)
	}
	var returns CfnFeedLogsMixin

	_jsii_.Invoke(
		c,
		"toLogGroup",
		[]interface{}{logGroup, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnFeedApplicationLogs) ToS3(bucket interfacesawss3.IBucketRef, props *CfnFeedApplicationLogsS3Props) CfnFeedLogsMixin {
	if err := c.validateToS3Parameters(bucket, props); err != nil {
		panic(err)
	}
	var returns CfnFeedLogsMixin

	_jsii_.Invoke(
		c,
		"toS3",
		[]interface{}{bucket, props},
		&returns,
	)

	return returns
}

