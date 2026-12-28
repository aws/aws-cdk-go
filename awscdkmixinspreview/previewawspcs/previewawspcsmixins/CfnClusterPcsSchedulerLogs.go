package previewawspcsmixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskinesisfirehose"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawss3"
)

// Builder for CfnClusterLogsMixin to generate PCS_SCHEDULER_LOGS for CfnCluster.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as pcs_mixins } from '@aws-cdk/mixins-preview/aws-pcs';
//   const cfnClusterPcsSchedulerLogs = new pcs_mixins.CfnClusterPcsSchedulerLogs();
//
type CfnClusterPcsSchedulerLogs interface {
	// Delivers logs to a pre-created delivery destination.
	//
	// Supported destinations are S3, CWL, FH
	// You are responsible for setting up the correct permissions for your delivery destination, toDestination() does not set up any permissions for you.
	// Delivery destinations that are imported from another stack using CfnDeliveryDestination.fromDeliveryDestinationArn() or CfnDeliveryDestination.fromDeliveryDestinationName() are supported by toDestination().
	ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnClusterPcsSchedulerLogsDestProps) CfnClusterLogsMixin
	// Send logs to a Firehose Delivery Stream.
	ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnClusterPcsSchedulerLogsFirehoseProps) CfnClusterLogsMixin
	// Send logs to a CloudWatch Log Group.
	ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnClusterPcsSchedulerLogsLogGroupProps) CfnClusterLogsMixin
	// Send logs to an S3 Bucket.
	ToS3(bucket interfacesawss3.IBucketRef, props *CfnClusterPcsSchedulerLogsS3Props) CfnClusterLogsMixin
}

// The jsii proxy struct for CfnClusterPcsSchedulerLogs
type jsiiProxy_CfnClusterPcsSchedulerLogs struct {
	_ byte // padding
}

// Experimental.
func NewCfnClusterPcsSchedulerLogs() CfnClusterPcsSchedulerLogs {
	_init_.Initialize()

	j := jsiiProxy_CfnClusterPcsSchedulerLogs{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_pcs.mixins.CfnClusterPcsSchedulerLogs",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnClusterPcsSchedulerLogs_Override(c CfnClusterPcsSchedulerLogs) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_pcs.mixins.CfnClusterPcsSchedulerLogs",
		nil, // no parameters
		c,
	)
}

func (c *jsiiProxy_CfnClusterPcsSchedulerLogs) ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnClusterPcsSchedulerLogsDestProps) CfnClusterLogsMixin {
	if err := c.validateToDestinationParameters(destination, props); err != nil {
		panic(err)
	}
	var returns CfnClusterLogsMixin

	_jsii_.Invoke(
		c,
		"toDestination",
		[]interface{}{destination, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnClusterPcsSchedulerLogs) ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnClusterPcsSchedulerLogsFirehoseProps) CfnClusterLogsMixin {
	if err := c.validateToFirehoseParameters(deliveryStream, props); err != nil {
		panic(err)
	}
	var returns CfnClusterLogsMixin

	_jsii_.Invoke(
		c,
		"toFirehose",
		[]interface{}{deliveryStream, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnClusterPcsSchedulerLogs) ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnClusterPcsSchedulerLogsLogGroupProps) CfnClusterLogsMixin {
	if err := c.validateToLogGroupParameters(logGroup, props); err != nil {
		panic(err)
	}
	var returns CfnClusterLogsMixin

	_jsii_.Invoke(
		c,
		"toLogGroup",
		[]interface{}{logGroup, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnClusterPcsSchedulerLogs) ToS3(bucket interfacesawss3.IBucketRef, props *CfnClusterPcsSchedulerLogsS3Props) CfnClusterLogsMixin {
	if err := c.validateToS3Parameters(bucket, props); err != nil {
		panic(err)
	}
	var returns CfnClusterLogsMixin

	_jsii_.Invoke(
		c,
		"toS3",
		[]interface{}{bucket, props},
		&returns,
	)

	return returns
}

