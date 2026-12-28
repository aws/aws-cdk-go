package previewawsshieldmixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskinesisfirehose"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawss3"
)

// Builder for CfnProtectionLogsMixin to generate FLOW_LOGS for CfnProtection.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as shield_mixins } from '@aws-cdk/mixins-preview/aws-shield';
//   const cfnProtectionFlowLogs = new shield_mixins.CfnProtectionFlowLogs();
//
type CfnProtectionFlowLogs interface {
	// Delivers logs to a pre-created delivery destination.
	//
	// Supported destinations are S3, CWL, FH
	// You are responsible for setting up the correct permissions for your delivery destination, toDestination() does not set up any permissions for you.
	// Delivery destinations that are imported from another stack using CfnDeliveryDestination.fromDeliveryDestinationArn() or CfnDeliveryDestination.fromDeliveryDestinationName() are supported by toDestination().
	ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnProtectionFlowLogsDestProps) CfnProtectionLogsMixin
	// Send logs to a Firehose Delivery Stream.
	ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnProtectionFlowLogsFirehoseProps) CfnProtectionLogsMixin
	// Send logs to a CloudWatch Log Group.
	ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnProtectionFlowLogsLogGroupProps) CfnProtectionLogsMixin
	// Send logs to an S3 Bucket.
	ToS3(bucket interfacesawss3.IBucketRef, props *CfnProtectionFlowLogsS3Props) CfnProtectionLogsMixin
}

// The jsii proxy struct for CfnProtectionFlowLogs
type jsiiProxy_CfnProtectionFlowLogs struct {
	_ byte // padding
}

// Experimental.
func NewCfnProtectionFlowLogs() CfnProtectionFlowLogs {
	_init_.Initialize()

	j := jsiiProxy_CfnProtectionFlowLogs{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_shield.mixins.CfnProtectionFlowLogs",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnProtectionFlowLogs_Override(c CfnProtectionFlowLogs) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_shield.mixins.CfnProtectionFlowLogs",
		nil, // no parameters
		c,
	)
}

func (c *jsiiProxy_CfnProtectionFlowLogs) ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnProtectionFlowLogsDestProps) CfnProtectionLogsMixin {
	if err := c.validateToDestinationParameters(destination, props); err != nil {
		panic(err)
	}
	var returns CfnProtectionLogsMixin

	_jsii_.Invoke(
		c,
		"toDestination",
		[]interface{}{destination, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnProtectionFlowLogs) ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnProtectionFlowLogsFirehoseProps) CfnProtectionLogsMixin {
	if err := c.validateToFirehoseParameters(deliveryStream, props); err != nil {
		panic(err)
	}
	var returns CfnProtectionLogsMixin

	_jsii_.Invoke(
		c,
		"toFirehose",
		[]interface{}{deliveryStream, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnProtectionFlowLogs) ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnProtectionFlowLogsLogGroupProps) CfnProtectionLogsMixin {
	if err := c.validateToLogGroupParameters(logGroup, props); err != nil {
		panic(err)
	}
	var returns CfnProtectionLogsMixin

	_jsii_.Invoke(
		c,
		"toLogGroup",
		[]interface{}{logGroup, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnProtectionFlowLogs) ToS3(bucket interfacesawss3.IBucketRef, props *CfnProtectionFlowLogsS3Props) CfnProtectionLogsMixin {
	if err := c.validateToS3Parameters(bucket, props); err != nil {
		panic(err)
	}
	var returns CfnProtectionLogsMixin

	_jsii_.Invoke(
		c,
		"toS3",
		[]interface{}{bucket, props},
		&returns,
	)

	return returns
}

