package previewawsentityresolutionmixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskinesisfirehose"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawss3"
)

// Builder for CfnIdMappingWorkflowLogsMixin to generate WORKFLOW_LOGS for CfnIdMappingWorkflow.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as entityresolution_mixins } from '@aws-cdk/mixins-preview/aws-entityresolution';
//   const cfnIdMappingWorkflowWorkflowLogs = new entityresolution_mixins.CfnIdMappingWorkflowWorkflowLogs();
//
type CfnIdMappingWorkflowWorkflowLogs interface {
	// Delivers logs to a pre-created delivery destination.
	//
	// Supported destinations are S3, CWL, FH
	// You are responsible for setting up the correct permissions for your delivery destination, toDestination() does not set up any permissions for you.
	// Delivery destinations that are imported from another stack using CfnDeliveryDestination.fromDeliveryDestinationArn() or CfnDeliveryDestination.fromDeliveryDestinationName() are supported by toDestination().
	ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnIdMappingWorkflowWorkflowLogsDestProps) CfnIdMappingWorkflowLogsMixin
	// Send logs to a Firehose Delivery Stream.
	ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnIdMappingWorkflowWorkflowLogsFirehoseProps) CfnIdMappingWorkflowLogsMixin
	// Send logs to a CloudWatch Log Group.
	ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnIdMappingWorkflowWorkflowLogsLogGroupProps) CfnIdMappingWorkflowLogsMixin
	// Send logs to an S3 Bucket.
	ToS3(bucket interfacesawss3.IBucketRef, props *CfnIdMappingWorkflowWorkflowLogsS3Props) CfnIdMappingWorkflowLogsMixin
}

// The jsii proxy struct for CfnIdMappingWorkflowWorkflowLogs
type jsiiProxy_CfnIdMappingWorkflowWorkflowLogs struct {
	_ byte // padding
}

// Experimental.
func NewCfnIdMappingWorkflowWorkflowLogs() CfnIdMappingWorkflowWorkflowLogs {
	_init_.Initialize()

	j := jsiiProxy_CfnIdMappingWorkflowWorkflowLogs{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_entityresolution.mixins.CfnIdMappingWorkflowWorkflowLogs",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnIdMappingWorkflowWorkflowLogs_Override(c CfnIdMappingWorkflowWorkflowLogs) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_entityresolution.mixins.CfnIdMappingWorkflowWorkflowLogs",
		nil, // no parameters
		c,
	)
}

func (c *jsiiProxy_CfnIdMappingWorkflowWorkflowLogs) ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnIdMappingWorkflowWorkflowLogsDestProps) CfnIdMappingWorkflowLogsMixin {
	if err := c.validateToDestinationParameters(destination, props); err != nil {
		panic(err)
	}
	var returns CfnIdMappingWorkflowLogsMixin

	_jsii_.Invoke(
		c,
		"toDestination",
		[]interface{}{destination, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnIdMappingWorkflowWorkflowLogs) ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnIdMappingWorkflowWorkflowLogsFirehoseProps) CfnIdMappingWorkflowLogsMixin {
	if err := c.validateToFirehoseParameters(deliveryStream, props); err != nil {
		panic(err)
	}
	var returns CfnIdMappingWorkflowLogsMixin

	_jsii_.Invoke(
		c,
		"toFirehose",
		[]interface{}{deliveryStream, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnIdMappingWorkflowWorkflowLogs) ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnIdMappingWorkflowWorkflowLogsLogGroupProps) CfnIdMappingWorkflowLogsMixin {
	if err := c.validateToLogGroupParameters(logGroup, props); err != nil {
		panic(err)
	}
	var returns CfnIdMappingWorkflowLogsMixin

	_jsii_.Invoke(
		c,
		"toLogGroup",
		[]interface{}{logGroup, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnIdMappingWorkflowWorkflowLogs) ToS3(bucket interfacesawss3.IBucketRef, props *CfnIdMappingWorkflowWorkflowLogsS3Props) CfnIdMappingWorkflowLogsMixin {
	if err := c.validateToS3Parameters(bucket, props); err != nil {
		panic(err)
	}
	var returns CfnIdMappingWorkflowLogsMixin

	_jsii_.Invoke(
		c,
		"toS3",
		[]interface{}{bucket, props},
		&returns,
	)

	return returns
}

