package previewawsbedrockagentcoremixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskinesisfirehose"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawss3"
)

// Builder for CfnWorkloadIdentityLogsMixin to generate APPLICATION_LOGS for CfnWorkloadIdentity.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnWorkloadIdentityApplicationLogs = new bedrockagentcore_mixins.CfnWorkloadIdentityApplicationLogs();
//
type CfnWorkloadIdentityApplicationLogs interface {
	// Delivers logs to a pre-created delivery destination.
	//
	// Supported destinations are S3, CWL, FH
	// You are responsible for setting up the correct permissions for your delivery destination, toDestination() does not set up any permissions for you.
	// Delivery destinations that are imported from another stack using CfnDeliveryDestination.fromDeliveryDestinationArn() or CfnDeliveryDestination.fromDeliveryDestinationName() are supported by toDestination().
	ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnWorkloadIdentityApplicationLogsDestProps) CfnWorkloadIdentityLogsMixin
	// Send logs to a Firehose Delivery Stream.
	ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnWorkloadIdentityApplicationLogsFirehoseProps) CfnWorkloadIdentityLogsMixin
	// Send logs to a CloudWatch Log Group.
	ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnWorkloadIdentityApplicationLogsLogGroupProps) CfnWorkloadIdentityLogsMixin
	// Send logs to an S3 Bucket.
	ToS3(bucket interfacesawss3.IBucketRef, props *CfnWorkloadIdentityApplicationLogsS3Props) CfnWorkloadIdentityLogsMixin
}

// The jsii proxy struct for CfnWorkloadIdentityApplicationLogs
type jsiiProxy_CfnWorkloadIdentityApplicationLogs struct {
	_ byte // padding
}

// Experimental.
func NewCfnWorkloadIdentityApplicationLogs() CfnWorkloadIdentityApplicationLogs {
	_init_.Initialize()

	j := jsiiProxy_CfnWorkloadIdentityApplicationLogs{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_bedrockagentcore.mixins.CfnWorkloadIdentityApplicationLogs",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnWorkloadIdentityApplicationLogs_Override(c CfnWorkloadIdentityApplicationLogs) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_bedrockagentcore.mixins.CfnWorkloadIdentityApplicationLogs",
		nil, // no parameters
		c,
	)
}

func (c *jsiiProxy_CfnWorkloadIdentityApplicationLogs) ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnWorkloadIdentityApplicationLogsDestProps) CfnWorkloadIdentityLogsMixin {
	if err := c.validateToDestinationParameters(destination, props); err != nil {
		panic(err)
	}
	var returns CfnWorkloadIdentityLogsMixin

	_jsii_.Invoke(
		c,
		"toDestination",
		[]interface{}{destination, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnWorkloadIdentityApplicationLogs) ToFirehose(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnWorkloadIdentityApplicationLogsFirehoseProps) CfnWorkloadIdentityLogsMixin {
	if err := c.validateToFirehoseParameters(deliveryStream, props); err != nil {
		panic(err)
	}
	var returns CfnWorkloadIdentityLogsMixin

	_jsii_.Invoke(
		c,
		"toFirehose",
		[]interface{}{deliveryStream, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnWorkloadIdentityApplicationLogs) ToLogGroup(logGroup interfacesawslogs.ILogGroupRef, props *CfnWorkloadIdentityApplicationLogsLogGroupProps) CfnWorkloadIdentityLogsMixin {
	if err := c.validateToLogGroupParameters(logGroup, props); err != nil {
		panic(err)
	}
	var returns CfnWorkloadIdentityLogsMixin

	_jsii_.Invoke(
		c,
		"toLogGroup",
		[]interface{}{logGroup, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnWorkloadIdentityApplicationLogs) ToS3(bucket interfacesawss3.IBucketRef, props *CfnWorkloadIdentityApplicationLogsS3Props) CfnWorkloadIdentityLogsMixin {
	if err := c.validateToS3Parameters(bucket, props); err != nil {
		panic(err)
	}
	var returns CfnWorkloadIdentityLogsMixin

	_jsii_.Invoke(
		c,
		"toS3",
		[]interface{}{bucket, props},
		&returns,
	)

	return returns
}

