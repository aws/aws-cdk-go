package previewawssesmixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskinesisfirehose"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawss3"
)

// Builder for CfnMailManagerRuleSetLogsMixin to generate APPLICATION_LOGS for CfnMailManagerRuleSet.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as ses_mixins } from '@aws-cdk/mixins-preview/aws-ses';
//   const cfnMailManagerRuleSetApplicationLogs = new ses_mixins.CfnMailManagerRuleSetApplicationLogs();
//
type CfnMailManagerRuleSetApplicationLogs interface {
	// Delivers logs to a pre-created delivery destination.
	//
	// Supported destinations are S3, CWL, FH
	// You are responsible for setting up the correct permissions for your delivery destination, toDestination() does not set up any permissions for you.
	// Delivery destinations that are imported from another stack using CfnDeliveryDestination.fromDeliveryDestinationArn() or CfnDeliveryDestination.fromDeliveryDestinationName() are supported by toDestination().
	ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnMailManagerRuleSetApplicationLogsDestProps) CfnMailManagerRuleSetLogsMixin
	// Send logs to a Firehose Delivery Stream.
	ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnMailManagerRuleSetApplicationLogsFirehoseProps) CfnMailManagerRuleSetLogsMixin
	// Send logs to a CloudWatch Log Group.
	ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnMailManagerRuleSetApplicationLogsLogGroupProps) CfnMailManagerRuleSetLogsMixin
	// Send logs to an S3 Bucket.
	ToS3(bucket interfacesawss3.IBucketRef, props *CfnMailManagerRuleSetApplicationLogsS3Props) CfnMailManagerRuleSetLogsMixin
}

// The jsii proxy struct for CfnMailManagerRuleSetApplicationLogs
type jsiiProxy_CfnMailManagerRuleSetApplicationLogs struct {
	_ byte // padding
}

// Experimental.
func NewCfnMailManagerRuleSetApplicationLogs() CfnMailManagerRuleSetApplicationLogs {
	_init_.Initialize()

	j := jsiiProxy_CfnMailManagerRuleSetApplicationLogs{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_ses.mixins.CfnMailManagerRuleSetApplicationLogs",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnMailManagerRuleSetApplicationLogs_Override(c CfnMailManagerRuleSetApplicationLogs) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_ses.mixins.CfnMailManagerRuleSetApplicationLogs",
		nil, // no parameters
		c,
	)
}

func (c *jsiiProxy_CfnMailManagerRuleSetApplicationLogs) ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnMailManagerRuleSetApplicationLogsDestProps) CfnMailManagerRuleSetLogsMixin {
	if err := c.validateToDestinationParameters(destination, props); err != nil {
		panic(err)
	}
	var returns CfnMailManagerRuleSetLogsMixin

	_jsii_.Invoke(
		c,
		"toDestination",
		[]interface{}{destination, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnMailManagerRuleSetApplicationLogs) ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnMailManagerRuleSetApplicationLogsFirehoseProps) CfnMailManagerRuleSetLogsMixin {
	if err := c.validateToFirehoseParameters(deliveryStream, props); err != nil {
		panic(err)
	}
	var returns CfnMailManagerRuleSetLogsMixin

	_jsii_.Invoke(
		c,
		"toFirehose",
		[]interface{}{deliveryStream, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnMailManagerRuleSetApplicationLogs) ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnMailManagerRuleSetApplicationLogsLogGroupProps) CfnMailManagerRuleSetLogsMixin {
	if err := c.validateToLogGroupParameters(logGroup, props); err != nil {
		panic(err)
	}
	var returns CfnMailManagerRuleSetLogsMixin

	_jsii_.Invoke(
		c,
		"toLogGroup",
		[]interface{}{logGroup, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnMailManagerRuleSetApplicationLogs) ToS3(bucket interfacesawss3.IBucketRef, props *CfnMailManagerRuleSetApplicationLogsS3Props) CfnMailManagerRuleSetLogsMixin {
	if err := c.validateToS3Parameters(bucket, props); err != nil {
		panic(err)
	}
	var returns CfnMailManagerRuleSetLogsMixin

	_jsii_.Invoke(
		c,
		"toS3",
		[]interface{}{bucket, props},
		&returns,
	)

	return returns
}

