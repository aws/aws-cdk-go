package previewawsbedrockagentcoremixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
)

// Builder for CfnWorkloadIdentityLogsMixin to generate TRACES for CfnWorkloadIdentity.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnWorkloadIdentityTraces = new bedrockagentcore_mixins.CfnWorkloadIdentityTraces();
//
type CfnWorkloadIdentityTraces interface {
	// Delivers logs to a pre-created delivery destination.
	//
	// Supported destinations are XRAY
	// You are responsible for setting up the correct permissions for your delivery destination, toDestination() does not set up any permissions for you.
	// Delivery destinations that are imported from another stack using CfnDeliveryDestination.fromDeliveryDestinationArn() or CfnDeliveryDestination.fromDeliveryDestinationName() are supported by toDestination().
	ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnWorkloadIdentityTracesDestProps) CfnWorkloadIdentityLogsMixin
	// Send traces to X-Ray.
	ToXRay(props *CfnWorkloadIdentityTracesXRayProps) CfnWorkloadIdentityLogsMixin
}

// The jsii proxy struct for CfnWorkloadIdentityTraces
type jsiiProxy_CfnWorkloadIdentityTraces struct {
	_ byte // padding
}

// Experimental.
func NewCfnWorkloadIdentityTraces() CfnWorkloadIdentityTraces {
	_init_.Initialize()

	j := jsiiProxy_CfnWorkloadIdentityTraces{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_bedrockagentcore.mixins.CfnWorkloadIdentityTraces",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnWorkloadIdentityTraces_Override(c CfnWorkloadIdentityTraces) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_bedrockagentcore.mixins.CfnWorkloadIdentityTraces",
		nil, // no parameters
		c,
	)
}

func (c *jsiiProxy_CfnWorkloadIdentityTraces) ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnWorkloadIdentityTracesDestProps) CfnWorkloadIdentityLogsMixin {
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

func (c *jsiiProxy_CfnWorkloadIdentityTraces) ToXRay(props *CfnWorkloadIdentityTracesXRayProps) CfnWorkloadIdentityLogsMixin {
	if err := c.validateToXRayParameters(props); err != nil {
		panic(err)
	}
	var returns CfnWorkloadIdentityLogsMixin

	_jsii_.Invoke(
		c,
		"toXRay",
		[]interface{}{props},
		&returns,
	)

	return returns
}

