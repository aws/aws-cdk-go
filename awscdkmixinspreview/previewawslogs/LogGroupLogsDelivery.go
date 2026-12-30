package previewawslogs

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
	"github.com/aws/constructs-go/constructs/v10"
)

// Delivers vended logs to a CloudWatch Log Group.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var logGroupRef ILogGroupRef
//
//   logGroupLogsDelivery := awscdkmixinspreview.Aws_logs.NewLogGroupLogsDelivery(logGroupRef, &DeliveryProps{
//   	MandatoryFields: &[]*string{
//   		jsii.String("mandatoryFields"),
//   	},
//   	OutputFormat: jsii.String("outputFormat"),
//   	ProvidedFields: &[]*string{
//   		jsii.String("providedFields"),
//   	},
//   })
//
// Experimental.
type LogGroupLogsDelivery interface {
	ILogsDelivery
	// Binds Log Group to a source resource for the purposes of log delivery and creates a delivery source, a delivery destination, and a connection between them.
	//
	// Note that delivery sources may be reused if one already exists for a source resource/log type pair.
	// Experimental.
	Bind(scope constructs.IConstruct, logType *string, sourceResourceArn *string) ILogsDeliveryConfig
}

// The jsii proxy struct for LogGroupLogsDelivery
type jsiiProxy_LogGroupLogsDelivery struct {
	jsiiProxy_ILogsDelivery
}

// Creates a new log group delivery.
// Experimental.
func NewLogGroupLogsDelivery(logGroup interfacesawslogs.ILogGroupRef, props *DeliveryProps) LogGroupLogsDelivery {
	_init_.Initialize()

	if err := validateNewLogGroupLogsDeliveryParameters(logGroup, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_LogGroupLogsDelivery{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_logs.LogGroupLogsDelivery",
		[]interface{}{logGroup, props},
		&j,
	)

	return &j
}

// Creates a new log group delivery.
// Experimental.
func NewLogGroupLogsDelivery_Override(l LogGroupLogsDelivery, logGroup interfacesawslogs.ILogGroupRef, props *DeliveryProps) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_logs.LogGroupLogsDelivery",
		[]interface{}{logGroup, props},
		l,
	)
}

func (l *jsiiProxy_LogGroupLogsDelivery) Bind(scope constructs.IConstruct, logType *string, sourceResourceArn *string) ILogsDeliveryConfig {
	if err := l.validateBindParameters(scope, logType, sourceResourceArn); err != nil {
		panic(err)
	}
	var returns ILogsDeliveryConfig

	_jsii_.Invoke(
		l,
		"bind",
		[]interface{}{scope, logType, sourceResourceArn},
		&returns,
	)

	return returns
}

