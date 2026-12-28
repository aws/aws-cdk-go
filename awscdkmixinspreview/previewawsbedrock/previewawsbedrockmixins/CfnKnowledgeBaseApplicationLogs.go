package previewawsbedrockmixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskinesisfirehose"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawss3"
)

// Builder for CfnKnowledgeBaseLogsMixin to generate APPLICATION_LOGS for CfnKnowledgeBase.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrock_mixins } from '@aws-cdk/mixins-preview/aws-bedrock';
//   const cfnKnowledgeBaseApplicationLogs = new bedrock_mixins.CfnKnowledgeBaseApplicationLogs();
//
type CfnKnowledgeBaseApplicationLogs interface {
	// Delivers logs to a pre-created delivery destination.
	//
	// Supported destinations are S3, CWL, FH
	// You are responsible for setting up the correct permissions for your delivery destination, toDestination() does not set up any permissions for you.
	// Delivery destinations that are imported from another stack using CfnDeliveryDestination.fromDeliveryDestinationArn() or CfnDeliveryDestination.fromDeliveryDestinationName() are supported by toDestination().
	ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnKnowledgeBaseApplicationLogsDestProps) CfnKnowledgeBaseLogsMixin
	// Send logs to a Firehose Delivery Stream.
	ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnKnowledgeBaseApplicationLogsFirehoseProps) CfnKnowledgeBaseLogsMixin
	// Send logs to a CloudWatch Log Group.
	ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnKnowledgeBaseApplicationLogsLogGroupProps) CfnKnowledgeBaseLogsMixin
	// Send logs to an S3 Bucket.
	ToS3(bucket interfacesawss3.IBucketRef, props *CfnKnowledgeBaseApplicationLogsS3Props) CfnKnowledgeBaseLogsMixin
}

// The jsii proxy struct for CfnKnowledgeBaseApplicationLogs
type jsiiProxy_CfnKnowledgeBaseApplicationLogs struct {
	_ byte // padding
}

// Experimental.
func NewCfnKnowledgeBaseApplicationLogs() CfnKnowledgeBaseApplicationLogs {
	_init_.Initialize()

	j := jsiiProxy_CfnKnowledgeBaseApplicationLogs{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_bedrock.mixins.CfnKnowledgeBaseApplicationLogs",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnKnowledgeBaseApplicationLogs_Override(c CfnKnowledgeBaseApplicationLogs) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_bedrock.mixins.CfnKnowledgeBaseApplicationLogs",
		nil, // no parameters
		c,
	)
}

func (c *jsiiProxy_CfnKnowledgeBaseApplicationLogs) ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnKnowledgeBaseApplicationLogsDestProps) CfnKnowledgeBaseLogsMixin {
	if err := c.validateToDestinationParameters(destination, props); err != nil {
		panic(err)
	}
	var returns CfnKnowledgeBaseLogsMixin

	_jsii_.Invoke(
		c,
		"toDestination",
		[]interface{}{destination, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnKnowledgeBaseApplicationLogs) ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnKnowledgeBaseApplicationLogsFirehoseProps) CfnKnowledgeBaseLogsMixin {
	if err := c.validateToFirehoseParameters(deliveryStream, props); err != nil {
		panic(err)
	}
	var returns CfnKnowledgeBaseLogsMixin

	_jsii_.Invoke(
		c,
		"toFirehose",
		[]interface{}{deliveryStream, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnKnowledgeBaseApplicationLogs) ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnKnowledgeBaseApplicationLogsLogGroupProps) CfnKnowledgeBaseLogsMixin {
	if err := c.validateToLogGroupParameters(logGroup, props); err != nil {
		panic(err)
	}
	var returns CfnKnowledgeBaseLogsMixin

	_jsii_.Invoke(
		c,
		"toLogGroup",
		[]interface{}{logGroup, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnKnowledgeBaseApplicationLogs) ToS3(bucket interfacesawss3.IBucketRef, props *CfnKnowledgeBaseApplicationLogsS3Props) CfnKnowledgeBaseLogsMixin {
	if err := c.validateToS3Parameters(bucket, props); err != nil {
		panic(err)
	}
	var returns CfnKnowledgeBaseLogsMixin

	_jsii_.Invoke(
		c,
		"toS3",
		[]interface{}{bucket, props},
		&returns,
	)

	return returns
}

