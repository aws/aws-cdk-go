package awsroute53


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   changeGuardrailProperty := &ChangeGuardrailProperty{
//   	Name: jsii.String("name"),
//   	Status: jsii.String("status"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-changeguardrail.html
//
type CfnHostedZone_ChangeGuardrailProperty struct {
	// The name of the Change Guardrail.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-changeguardrail.html#cfn-route53-hostedzone-changeguardrail-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// The status of the Change Guardrail.
	//
	// ENABLED makes Route 53 block the corresponding destructive change; DISABLED turns the guardrail off.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-changeguardrail.html#cfn-route53-hostedzone-changeguardrail-status
	//
	Status *string `field:"required" json:"status" yaml:"status"`
}

