package previewawsbedrockagentcoremixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
)

// Builder for CfnCodeInterpreterCustomLogsMixin to generate TRACES for CfnCodeInterpreterCustom.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnCodeInterpreterCustomTraces = new bedrockagentcore_mixins.CfnCodeInterpreterCustomTraces();
//
type CfnCodeInterpreterCustomTraces interface {
	// Delivers logs to a pre-created delivery destination.
	//
	// Supported destinations are XRAY
	// You are responsible for setting up the correct permissions for your delivery destination, toDestination() does not set up any permissions for you.
	// Delivery destinations that are imported from another stack using CfnDeliveryDestination.fromDeliveryDestinationArn() or CfnDeliveryDestination.fromDeliveryDestinationName() are supported by toDestination().
	ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnCodeInterpreterCustomTracesDestProps) CfnCodeInterpreterCustomLogsMixin
	// Send traces to X-Ray.
	ToXRay(props *CfnCodeInterpreterCustomTracesXRayProps) CfnCodeInterpreterCustomLogsMixin
}

// The jsii proxy struct for CfnCodeInterpreterCustomTraces
type jsiiProxy_CfnCodeInterpreterCustomTraces struct {
	_ byte // padding
}

// Experimental.
func NewCfnCodeInterpreterCustomTraces() CfnCodeInterpreterCustomTraces {
	_init_.Initialize()

	j := jsiiProxy_CfnCodeInterpreterCustomTraces{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_bedrockagentcore.mixins.CfnCodeInterpreterCustomTraces",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnCodeInterpreterCustomTraces_Override(c CfnCodeInterpreterCustomTraces) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_bedrockagentcore.mixins.CfnCodeInterpreterCustomTraces",
		nil, // no parameters
		c,
	)
}

func (c *jsiiProxy_CfnCodeInterpreterCustomTraces) ToDestination(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnCodeInterpreterCustomTracesDestProps) CfnCodeInterpreterCustomLogsMixin {
	if err := c.validateToDestinationParameters(destination, props); err != nil {
		panic(err)
	}
	var returns CfnCodeInterpreterCustomLogsMixin

	_jsii_.Invoke(
		c,
		"toDestination",
		[]interface{}{destination, props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnCodeInterpreterCustomTraces) ToXRay(props *CfnCodeInterpreterCustomTracesXRayProps) CfnCodeInterpreterCustomLogsMixin {
	if err := c.validateToXRayParameters(props); err != nil {
		panic(err)
	}
	var returns CfnCodeInterpreterCustomLogsMixin

	_jsii_.Invoke(
		c,
		"toXRay",
		[]interface{}{props},
		&returns,
	)

	return returns
}

